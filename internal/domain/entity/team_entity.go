package entity

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Team struct {
	gorm.Model

	UUID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex;default:gen_random_uuid()"`
	Name    string    `gorm:"type:text;not null"`
	OrderNo uint      `gorm:"type:smallint;not null;default:0"`

	DepartmentID uint `gorm:"not null;index"`

	Department *Department `gorm:"foreignKey:DepartmentID"`

	TeamMembers []TeamMember `gorm:"foreignKey:TeamID"`
}
