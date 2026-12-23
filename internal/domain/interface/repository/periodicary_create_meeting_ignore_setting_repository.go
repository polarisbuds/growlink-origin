package repository_interface

import (
	"growlink/internal/domain/entity"

	"github.com/google/uuid"
)

//go:generate go tool mockgen -typed -source=$GOFILE -destination=mock/mock_$GOFILE -package=mock

type PeriodicaryCreateMeetingIgnoreSettingRepository interface {
	GetAll() ([]entity.PeriodicaryCreateMeetingIgnoreSetting, error)
	GetByUUID(id uuid.UUID) (*entity.PeriodicaryCreateMeetingIgnoreSetting, error)
	GetByUUIDs(uuids []uuid.UUID) ([]entity.PeriodicaryCreateMeetingIgnoreSetting, error)
	Create(row *entity.PeriodicaryCreateMeetingIgnoreSetting) error
	Creates(rows []entity.PeriodicaryCreateMeetingIgnoreSetting) error
	DeleteByUUID(id uuid.UUID) error
	DeleteByUUIDs(uuids []uuid.UUID) error
}