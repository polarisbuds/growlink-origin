package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PeriodicaryCreateMeetingIgnoreSetting struct {
	gorm.Model

	UUID        uuid.UUID `gorm:"type:uuid;not null;uniqueIndex;default:gen_random_uuid()"`
	Description string    `gorm:"type:text;not null"`
	IgnoredAt   time.Time `gorm:"not null;uniqueIndex"`
}

func (PeriodicaryCreateMeetingIgnoreSetting) TableName() string {
	return "periodicary_create_meeting_ignore_settings"
}