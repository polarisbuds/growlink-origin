package entity

import (
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	UUID        uuid.UUID `gorm:"type:uuid;not null;uniqueIndex;default:gen_random_uuid()"`
	Name        string    `gorm:"type:text;not null;uniqueIndex:idx_users_email,where:deleted_at IS NULL"`
	Email       string    `gorm:"type:text;not null;uniqueIndex:idx_users_email,where:deleted_at IS NULL"`
	Password    *string   `gorm:"type:text"`
	ImageURI    *string   `gorm:"type:text"`
	ImageBase64 *string   `gorm:"-"`

	Authority                       valueobject.Authority  `gorm:"type:smallint;not null;index"`
	SystemRole                      valueobject.SystemRole `gorm:"type:smallint;not null;default:1;index"`
	Suspended                       bool                   `gorm:"not null;default:false;index"`
	LineWorksID                     string                 `gorm:"type:text;not null;default:''"`
	NotifyRemindEnabled             bool                   `gorm:"not null;default:false"`
	NotifySubmitEnabled             bool                   `gorm:"not null;default:false"`
	NotifyCancelSubmittedEnabled    bool                   `gorm:"not null;default:false"`
	NotifyCreateMeetingEnabled      bool                   `gorm:"not null;default:false"`
	NotifySetImplementDateEnabled   bool                   `gorm:"not null;default:false"`
	NotifyClearImplementDateEnabled bool                   `gorm:"not null;default:false"`
	Hidden                          bool                   `gorm:"not null;default:false"`

	TeamMembers []TeamMember `gorm:"foreignKey:MemberID;references:ID"`

	DepartmentMembers []DepartmentMember `gorm:"foreignKey:UserID;references:ID"`
}

func (u *User) AllowsLineWorksNotify(kind valueobject.LineWorksMessageKind) bool {
	if u == nil {
		return false
	}
	switch kind {
	case valueobject.LineWorksMessageKindUnsubmitted, valueobject.LineWorksMessageKindNotConducted:
		return u.NotifyRemindEnabled
	case valueobject.LineWorksMessageKindSubmit:
		return u.NotifySubmitEnabled
	case valueobject.LineWorksMessageKindCancelSubmitted:
		return u.NotifyCancelSubmittedEnabled
	case valueobject.LineWorksMessageKindCreateMeetingByManual:
		return u.NotifyCreateMeetingEnabled
	case valueobject.LineWorksMessageKindCreateMeetingByAuto:
		return u.NotifyCreateMeetingEnabled
	case valueobject.LineWorksMessageKindSetImplementDate:
		return u.NotifySetImplementDateEnabled
	case valueobject.LineWorksMessageKindClearImplementDate:
		return u.NotifyClearImplementDateEnabled
	default:
		return false
	}
}
