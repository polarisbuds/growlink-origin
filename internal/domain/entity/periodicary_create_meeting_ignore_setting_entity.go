package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PeriodicaryCreateMeetingIgnoreSetting struct {
	gorm.Model

	UUID          uuid.UUID `gorm:"type:uuid;not null;uniqueIndex;default:gen_random_uuid()"`
	Description   string    `gorm:"type:text;not null"`
	IgnoredAtFrom time.Time `gorm:"not null;uniqueIndex:idx_periodicary_ignore_range"`
	IgnoredAtTo   time.Time `gorm:"not null;uniqueIndex:idx_periodicary_ignore_range"`

	UserID uint  `gorm:"not null;index"`
	User   *User `gorm:"foreignKey:UserID"`
}

func (PeriodicaryCreateMeetingIgnoreSetting) TableName() string {
	return "periodicary_create_meeting_ignore_settings"
}