package entity

import (
	"time"

	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Meeting struct {
	gorm.Model

	UUID          uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex;default:gen_random_uuid()"`
	ScheduledAt   time.Time  `gorm:"not null;index"`
	ImplementedAt *time.Time `gorm:"index"`

	Status          valueobject.MeetingStatus `gorm:"type:smallint;not null;index"`
	TemplateID      uint                      `gorm:"not null;index"`
	PairingID       uint                      `gorm:"not null;index"`
	CreatedByUserID uint                      `gorm:"not null;default:0;index"`

	Template *Template `gorm:"foreignKey:TemplateID"`
	Pairing  *Pairing  `gorm:"foreignKey:PairingID"`

	Answers         []Answer         `gorm:"foreignKey:MeetingID"`
	MeetingComments []MeetingComment `gorm:"foreignKey:MeetingID"`
	Sharers         []MeetingSharer  `gorm:"foreignKey:MeetingID"`
}
