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

	if err := migrateMeetingScheduledAt(db); err != nil {
		return nil, err
	}

	if err := migratePeriodicaryIgnoreSettingRange(db); err != nil {
		return nil, err
	}

	if err := AutoMigrate(db); err != nil {
		return nil, err
	}

	if err := migrateSystemSettingsNotifyColumns(db); err != nil {
		return nil, err
	}

	if err := migrateLineWorksSubmitAndNotConductedKinds(db); err != nil {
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
		&entity.PeriodicaryCreateMeetingIgnoreSetting{},

		// マスタテーブル
		&entity.Role{},
	); err != nil {
		return fmt.Errorf("スキーマのマイグレーションに失敗しました: %w", err)
	}
	return nil
}

func migrateMeetingScheduledAt(db *gorm.DB) error {
	if !db.Migrator().HasTable("meetings") {
		return nil
	}
	if !db.Migrator().HasColumn(&entity.Meeting{}, "ScheduledAt") {
		if err := db.Exec(`ALTER TABLE meetings ADD COLUMN IF NOT EXISTS scheduled_at timestamptz`).Error; err != nil {
			return fmt.Errorf("scheduled_at の追加に失敗しました: %w", err)
		}
	}
	if meetingScheduledAtNotNull(db) {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
UPDATE meetings
SET scheduled_at = implemented_at
WHERE scheduled_at IS NULL AND implemented_at IS NOT NULL
`).Error; err != nil {
			return fmt.Errorf("scheduled_at の実施日からの移行に失敗しました: %w", err)
		}
		if err := tx.Exec(`
UPDATE meetings
SET scheduled_at = (
	date_trunc('month', created_at AT TIME ZONE 'Asia/Tokyo') AT TIME ZONE 'Asia/Tokyo'
)
WHERE scheduled_at IS NULL
`).Error; err != nil {
			return fmt.Errorf("scheduled_at の年月補完に失敗しました: %w", err)
		}
		if err := tx.Exec(`
UPDATE meetings
SET implemented_at = NULL
WHERE status <> ? AND implemented_at IS NOT NULL
`, valueobject.MeetingStatusDone).Error; err != nil {
			return fmt.Errorf("未完了面談の implemented_at クリアに失敗しました: %w", err)
		}
		if err := tx.Exec(`ALTER TABLE meetings ALTER COLUMN scheduled_at SET NOT NULL`).Error; err != nil {
			return fmt.Errorf("scheduled_at の NOT NULL 化に失敗しました: %w", err)
		}
		return nil
	})
}

func meetingScheduledAtNotNull(db *gorm.DB) bool {
	cols, err := db.Migrator().ColumnTypes("meetings")
	if err != nil {
		return false
	}
	for idx := range cols {
		if cols[idx].Name() != "scheduled_at" {
			continue
		}
		nullable, ok := cols[idx].Nullable()
		return ok && !nullable
	}
	return false
}

func migratePeriodicaryIgnoreSettingRange(db *gorm.DB) error {
	const table = "periodicary_create_meeting_ignore_settings"
	if !db.Migrator().HasTable(table) {
		return nil
	}
	if !db.Migrator().HasColumn(table, "ignored_at") {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if !tx.Migrator().HasColumn(table, "ignored_at_from") {
			if err := tx.Exec(`ALTER TABLE periodicary_create_meeting_ignore_settings ADD COLUMN ignored_at_from timestamptz`).Error; err != nil {
				return fmt.Errorf("除外開始日時列の追加に失敗しました: %w", err)
			}
		}
		if !tx.Migrator().HasColumn(table, "ignored_at_to") {
			if err := tx.Exec(`ALTER TABLE periodicary_create_meeting_ignore_settings ADD COLUMN ignored_at_to timestamptz`).Error; err != nil {
				return fmt.Errorf("除外終了日時列の追加に失敗しました: %w", err)
			}
		}
		if err := tx.Exec(`
UPDATE periodicary_create_meeting_ignore_settings
SET ignored_at_from = ignored_at,
    ignored_at_to = ignored_at
WHERE ignored_at IS NOT NULL
  AND (ignored_at_from IS NULL OR ignored_at_to IS NULL)
`).Error; err != nil {
			return fmt.Errorf("定期面談作成除外設定の期間列への移行に失敗しました: %w", err)
		}
		if err := tx.Exec(`ALTER TABLE periodicary_create_meeting_ignore_settings ALTER COLUMN ignored_at_from SET NOT NULL`).Error; err != nil {
			return fmt.Errorf("除外開始日時の NOT NULL 化に失敗しました: %w", err)
		}
		if err := tx.Exec(`ALTER TABLE periodicary_create_meeting_ignore_settings ALTER COLUMN ignored_at_to SET NOT NULL`).Error; err != nil {
			return fmt.Errorf("除外終了日時の NOT NULL 化に失敗しました: %w", err)
		}
		if err := tx.Exec(`ALTER TABLE periodicary_create_meeting_ignore_settings DROP COLUMN IF EXISTS ignored_at`).Error; err != nil {
			return fmt.Errorf("定期面談作成除外設定の旧除外日時列の削除に失敗しました: %w", err)
		}
		return nil
	})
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
	valueobject.LineWorksMessageKindCreateMeetingByManual,
	valueobject.LineWorksMessageKindCreateMeetingByAuto,
	valueobject.LineWorksMessageKindSetImplementDate,
	valueobject.LineWorksMessageKindClearImplementDate,
}

// migrateLineWorksSubmitAndNotConductedKinds は提出=3 / 未実施=2 だった既存行を、
// 提出=2 / 未実施=3 へ入れ替える。既に新番号なら何もしない。
func migrateLineWorksSubmitAndNotConductedKinds(db *gorm.DB) error {
	if !db.Migrator().HasTable("line_works_message_settings") {
		return nil
	}
	if !db.Migrator().HasColumn("line_works_message_settings", "kind") {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`LOCK TABLE line_works_message_settings IN SHARE ROW EXCLUSIVE MODE`).Error; err != nil {
			return fmt.Errorf("LINE WORKS通知設定テーブルのロックに失敗しました: %w", err)
		}
		needsSwap, err := lineWorksSubmitAndNotConductedKindsNeedSwap(tx)
		if err != nil {
			return err
		}
		if !needsSwap {
			return nil
		}
		return swapLineWorksSubmitAndNotConductedKinds(tx)
	})
}

func lineWorksSubmitAndNotConductedKindsNeedSwap(db *gorm.DB) (bool, error) {
	const (
		oldNotConductedKind = 2
		oldSubmitKind       = 3
	)
	var count int64
	if err := db.Model(&entity.LineWorksMessageSetting{}).
		Where("(title = ? AND kind = ?) OR (title = ? AND kind = ?)",
			valueobject.LineWorksMessageKindSubmit.DefaultTitle(), oldSubmitKind,
			valueobject.LineWorksMessageKindNotConducted.DefaultTitle(), oldNotConductedKind,
		).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("LINE WORKS通知種別の互換確認に失敗しました: %w", err)
	}
	return count > 0, nil
}

func swapLineWorksSubmitAndNotConductedKinds(tx *gorm.DB) error {
	const (
		swapTempKind        = -1
		oldNotConductedKind = 2
		oldSubmitKind       = 3
	)
	submitTitle := valueobject.LineWorksMessageKindSubmit.DefaultTitle()
	notConductedTitle := valueobject.LineWorksMessageKindNotConducted.DefaultTitle()
	if err := tx.Exec(
		`UPDATE line_works_message_settings SET kind = ? WHERE title = ? AND kind = ?`,
		swapTempKind, notConductedTitle, oldNotConductedKind,
	).Error; err != nil {
		return fmt.Errorf("LINE WORKS通知種別の一時退避に失敗しました: %w", err)
	}
	if err := tx.Exec(
		`UPDATE line_works_message_settings SET kind = ? WHERE title = ? AND kind = ?`,
		valueobject.LineWorksMessageKindSubmit, submitTitle, oldSubmitKind,
	).Error; err != nil {
		return fmt.Errorf("LINE WORKS提出通知種別の移行に失敗しました: %w", err)
	}
	if err := tx.Exec(
		`UPDATE line_works_message_settings SET kind = ? WHERE title = ? AND kind = ?`,
		valueobject.LineWorksMessageKindNotConducted, notConductedTitle, swapTempKind,
	).Error; err != nil {
		return fmt.Errorf("LINE WORKS未実施通知種別の移行に失敗しました: %w", err)
	}
	return nil
}

func backfillLineWorksMessageKind(db *gorm.DB) error {
	if !db.Migrator().HasTable("line_works_message_settings") {
		return nil
	}
	for title, kind := range map[string]valueobject.LineWorksMessageKind{
		"未提出":      valueobject.LineWorksMessageKindUnsubmitted,
		"提出":       valueobject.LineWorksMessageKindSubmit,
		"未実施":      valueobject.LineWorksMessageKindNotConducted,
		"提出取消":     valueobject.LineWorksMessageKindCancelSubmitted,
		"面談作成(手動)": valueobject.LineWorksMessageKindCreateMeetingByManual,
		"面談作成(自動)": valueobject.LineWorksMessageKindCreateMeetingByAuto,
		"面談日変更":    valueobject.LineWorksMessageKindSetImplementDate,
		"面談日設定":    valueobject.LineWorksMessageKindSetImplementDate,
		"面談日削除":    valueobject.LineWorksMessageKindClearImplementDate,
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
