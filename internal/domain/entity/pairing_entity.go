package entity

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Pairing struct {
	gorm.Model

	UUID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex;default:gen_random_uuid()"`

	MentorID        uint `gorm:"not null;index"`
	MenteeID        uint `gorm:"not null;index"`
	CreatedByUserID uint `gorm:"not null;default:0;index"`
	IsTemporary     bool `gorm:"not null;default:false;index"`

	Mentor *User `gorm:"foreignKey:MentorID"`
	Mentee *User `gorm:"foreignKey:MenteeID"`

	Meetings []Meeting       `gorm:"foreignKey:PairingID"`
	Sharers  []PairingSharer `gorm:"foreignKey:PairingID"`
}

func (p *Pairing) IsActive() bool {
	if p == nil {
		return false
	}
	return p.Mentee != nil && !p.Mentee.DeletedAt.Valid && p.Mentor != nil && !p.Mentor.DeletedAt.Valid
}
