package infrastructure

import (
	"fmt"
	"time"

	"growlink/internal/domain/entity"
	"growlink/internal/domain/valueobject"
	"growlink/internal/shared/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgresqlDB(dsn string) (*gorm.DB, error) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		return nil, fmt.Errorf("タイムゾーンの読み込みに失敗しました: %w", err)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NowFunc: func() time.Time {
			return time.Now().In(jst)
		},
	})

	if err != nil {
		return nil, fmt.Errorf("PostgreSQLへの接続に失敗しました: %w", err)
	}

	if err := renameLineWorksSettingsTable(db); err != nil {
		return nil, err
	}

	if err := AutoMigrate(db); err != nil {
		return nil, err
	}

	if err := migrateSystemSettingsNotifyColumns(db); err != nil {
		return nil, err
	}

	if err := backfillLineWorksMessageKind(db); err != nil {
		return nil, err
	}

	if err := ensureLineWorksDefaultMessages(db); err != nil {
		return nil, err
	}

	if config.IsProduct() {
		if err := genInitData(db); err != nil {
			return nil, err
		}
	}

	if config.IsDevelop() {
		if err := genSeed(db); err != nil {
			return nil, err
		}
	}

	return db, nil
}

// AutoMigrate applies the GORM schema for all domain entities.
// Production and test environments share this migration list.
func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		// トランザクションテーブル
		&entity.User{},
		&entity.Department{},
		&entity.Team{},
		&entity.TeamMember{},
		&entity.DepartmentMember{},
		&entity.Pairing{},
		&entity.PairingSharer{},
		&entity.Meeting{},
		&entity.MeetingSharer{},
		&entity.Template{},
		&entity.Topic{},
		&entity.Answer{},
		&entity.MeetingComment{},
		&entity.AnswerComment{},
		&entity.SystemSettings{},
		&entity.DepartmentHierarchy{},
		&entity.LineWorksMessageSetting{},

		// マスタテーブル
		&entity.Role{},
	); err != nil {
		return fmt.Errorf("スキーマのマイグレーションに失敗しました: %w", err)
	}
	return nil
}

func migrateSystemSettingsNotifyColumns(db *gorm.DB) error {
	if !db.Migrator().HasTable("system_settings") {
		return nil
	}
	if db.Migrator().HasColumn(&entity.SystemSettings{}, "RemindTime") {
		if err := db.Exec(`
UPDATE system_settings
SET notify_time = remind_time
WHERE (notify_time IS NULL OR notify_time = '') AND remind_time IS NOT NULL AND remind_time != ''
`).Error; err != nil {
			return fmt.Errorf("通知時刻の移行に失敗しました: %w", err)
		}
	}
	legacy := []string{
		"remind_auto_send",
		"remind_mode",
		"remind_days_before",
		"remind_weekday",
		"remind_time",
	}
	for _, col := range legacy {
		if err := db.Exec("ALTER TABLE system_settings DROP COLUMN IF EXISTS " + col).Error; err != nil {
			return fmt.Errorf("旧リマインド列の削除に失敗しました: %w", err)
		}
	}
	return nil
}

func renameLineWorksSettingsTable(db *gorm.DB) error {
	if db.Migrator().HasTable("line_works_settings") && !db.Migrator().HasTable("line_works_message_settings") {
		if err := db.Exec("ALTER TABLE line_works_settings RENAME TO line_works_message_settings").Error; err != nil {
			return fmt.Errorf("LINE WORKS設定テーブルの改名に失敗しました: %w", err)
		}
	}
	return nil
}

var lineWorksDefaultKinds = []valueobject.LineWorksMessageKind{
	valueobject.LineWorksMessageKindUnsubmitted,
	valueobject.LineWorksMessageKindSubmit,
	valueobject.LineWorksMessageKindNotConducted,
	valueobject.LineWorksMessageKindCancelSubmitted,
	valueobject.LineWorksMessageKindCreateMeeting,
	valueobject.LineWorksMessageKindSetImplementDate,
	valueobject.LineWorksMessageKindClearImplementDate,
}

func backfillLineWorksMessageKind(db *gorm.DB) error {
	if !db.Migrator().HasTable("line_works_message_settings") {
		return nil
	}
	for title, kind := range map[string]valueobject.LineWorksMessageKind{
		"未提出":   valueobject.LineWorksMessageKindUnsubmitted,
		"提出":    valueobject.LineWorksMessageKindSubmit,
		"未実施":   valueobject.LineWorksMessageKindNotConducted,
		"提出取消":  valueobject.LineWorksMessageKindCancelSubmitted,
		"面談作成":  valueobject.LineWorksMessageKindCreateMeeting,
		"面談日変更":  valueobject.LineWorksMessageKindSetImplementDate,
		"面談日設定":  valueobject.LineWorksMessageKindSetImplementDate,
		"面談日初期化": valueobject.LineWorksMessageKindClearImplementDate,
	} {
		if err := db.Model(&entity.LineWorksMessageSetting{}).
			Where("title = ? AND (kind = 0 OR kind IS NULL)", title).
			Update("kind", kind).Error; err != nil {
			return fmt.Errorf("LINE WORKS通知種別の補完に失敗しました: %w", err)
		}
	}
	return nil
}

func ensureLineWorksDefaultMessages(db *gorm.DB) error {
	for _, kind := range lineWorksDefaultKinds {
		var count int64
		if err := db.Model(&entity.LineWorksMessageSetting{}).Where("kind = ?", kind).Count(&count).Error; err != nil {
			return fmt.Errorf("LINE WORKS初期通知の確認に失敗しました: %w", err)
		}
		if count > 0 {
			continue
		}
		content, ok := kind.DefaultContent()
		if !ok {
			continue
		}
		if err := db.Create(&entity.LineWorksMessageSetting{
			Kind:    kind,
			Title:   kind.DefaultTitle(),
			Content: content,
		}).Error; err != nil {
			return fmt.Errorf("LINE WORKS初期通知の作成に失敗しました: %w", err)
		}
	}
	return nil
}

func dropTemplateDisplayNo(db *gorm.DB) error {
	if err := db.Exec("ALTER TABLE templates DROP COLUMN IF EXISTS display_no").Error; err != nil {
		return fmt.Errorf("テンプレート表示順列の削除に失敗しました: %w", err)
	}
	return nil
}

func dropRoleRank(db *gorm.DB) error {
	if err := db.Exec("ALTER TABLE roles DROP COLUMN IF EXISTS rank").Error; err != nil {
		return fmt.Errorf("ロール順位列の削除に失敗しました: %w", err)
	}
	return nil
}

func dropDepartmentRolesTable(db *gorm.DB) error {
	if err := db.Exec("DROP TABLE IF EXISTS department_roles").Error; err != nil {
		return fmt.Errorf("部署ロールテーブルの削除に失敗しました: %w", err)
	}
	return nil
}

func ensureTemplateDefaultIndex(db *gorm.DB) error {
	if err := db.Exec(`
CREATE UNIQUE INDEX IF NOT EXISTS idx_templates_one_default
ON templates ((true))
WHERE is_default AND deleted_at IS NULL
`).Error; err != nil {
		return fmt.Errorf("初期テンプレートの一意制約の作成に失敗しました: %w", err)
	}
	return nil
}

// backfillTemplateIsDefault sets is_default on system_settings.default_template_id when no template is marked default yet.
func backfillTemplateIsDefault(db *gorm.DB) error {
	var defaultCount int64
	if err := db.Model(&entity.Template{}).Where("is_default = ? AND deleted_at IS NULL", true).Count(&defaultCount).Error; err != nil {
		return fmt.Errorf("初期テンプレートの確認に失敗しました: %w", err)
	}
	if defaultCount > 0 {
		return nil
	}
	var settings entity.SystemSettings
	if err := db.First(&settings).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return fmt.Errorf("システム設定の取得に失敗しました: %w", err)
	}
	if settings.DefaultTemplateID == 0 {
		return nil
	}
	if err := db.Model(&entity.Template{}).
		Where("id = ? AND deleted_at IS NULL", settings.DefaultTemplateID).
		Update("is_default", true).Error; err != nil {
		return fmt.Errorf("初期テンプレートの設定に失敗しました: %w", err)
	}
	return nil
}

func dropLegacyOperationTargetTables(db *gorm.DB) error {
	tables := []string{
		"user_reference_users",
		"user_reference_teams",
		"user_reference_departments",
		"user_relationships",
	}
	for _, table := range tables {
		if err := db.Exec("DROP TABLE IF EXISTS " + table + " CASCADE").Error; err != nil {
			return fmt.Errorf("旧テーブルの削除に失敗しました: %w", err)
		}
	}
	return nil
}
