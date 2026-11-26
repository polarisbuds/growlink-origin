package entity

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Department struct {
	gorm.Model

	UUID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex;default:gen_random_uuid()"`
	Name    string    `gorm:"type:text;not null"`
	OrderNo uint      `gorm:"type:smallint;not null;default:0"`

	HeadUserID uint `gorm:"not null;default:0;index"`

	Teams []Team `gorm:"foreignKey:DepartmentID;references:ID"`

	ParentHierarchies []DepartmentHierarchy `gorm:"foreignKey:ParentDepartmentID;references:ID"`
	ChildHierarchies  []DepartmentHierarchy `gorm:"foreignKey:ChildDepartmentID;references:ID"`
	DepartmentMembers []DepartmentMember    `gorm:"foreignKey:DepartmentID;references:ID"`
}
