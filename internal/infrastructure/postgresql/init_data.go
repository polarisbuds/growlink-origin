package infrastructure

import (
	"fmt"

	"growlink/internal/domain/entity"
	"growlink/internal/domain/valueobject"

	"gorm.io/gorm"
)

var initRoleNames = []string{
	"メンバー", "AM", "SM", "M", "副部長", "部長", "本部長", "室長", "社長",
}

const (
	initAdminName     = "システム管理者"
	initAdminEmail    = "system_admin@growlink.pub"
	initTemplateTitle = "1on1_PSTC"
)

func genInitData(db *gorm.DB) error {
	var count int64
	if err := db.Model(&entity.SystemSettings{}).Count(&count).Error; err != nil {
		return fmt.Errorf("初期データの確認に失敗しました: %w", err)
	}
	if count > 0 {
		return nil
	}

	blankPassword := ""
	return db.Transaction(func(tx *gorm.DB) error {
		roles := make([]*entity.Role, 0, len(initRoleNames))
		for i := range initRoleNames {
			roles = append(roles, &entity.Role{Name: initRoleNames[i]})
		}
		if err := tx.Create(roles).Error; err != nil {
			return fmt.Errorf("genInitData: roles: %w", err)
		}

		admin := &entity.User{
			Name:       initAdminName,
			Email:      initAdminEmail,
			Password:   &blankPassword,
			Authority:  valueobject.AuthorityGeneral,
			SystemRole: valueobject.SystemRoleAdmin,
		}
		if err := tx.Create(admin).Error; err != nil {
			return fmt.Errorf("genInitData: admin user: %w", err)
		}

		template := &entity.Template{
			Title:       initTemplateTitle,
			Description: "",
			IsSample:    true,
			IsDefault:   true,
			UserID:      admin.ID,
		}
		if err := tx.Create(template).Error; err != nil {
			return fmt.Errorf("genInitData: template: %w", err)
		}

		topic := &entity.Topic{
			DisplayNo:  1,
			Question:   "",
			IsRequire:  false,
			TemplateID: template.ID,
		}
		if err := tx.Create(topic).Error; err != nil {
			return fmt.Errorf("genInitData: topic: %w", err)
		}

		settings := &entity.SystemSettings{
			MeetingWeek:        1,
			MeetingWeekday:     1,
			DefaultTemplateID:  template.ID,
			LogOutputPath:      "",
			LogFilePrefix:      "",
			NotifyStartWeek:    1,
			NotifyIntervalDays: 1,
			NotifyTime:         "09:00",
		}
		if err := tx.Create(settings).Error; err != nil {
			return fmt.Errorf("genInitData: system settings: %w", err)
		}

		return nil
	})
}
