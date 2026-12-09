package entity

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SystemSettings struct {
	gorm.Model

	UUID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex;default:gen_random_uuid()"`

	NotifyStartWeek   int    `gorm:"not null;default:1"`
	NotifyTime        string `gorm:"type:text;not null;default:'09:00'"`
	NotifyAtMonday    bool   `gorm:"not null;default:true"`
	NotifyAtTuesday   bool   `gorm:"not null;default:true"`
	NotifyAtWednesday bool   `gorm:"not null;default:true"`
	NotifyAtThursday  bool   `gorm:"not null;default:true"`
	NotifyAtFriday    bool   `gorm:"not null;default:true"`
}
