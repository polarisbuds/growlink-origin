package outputmodel

import (
	"growlink/internal/domain/valueobject"
	"time"
)

type MeetingOutput struct {
	ID                  uint                      `json:"-"`
	UUID                string                    `json:"uuid"`
	ScheduledAtString   string                    `json:"scheduledAtString"`
	ScheduledAt         time.Time                 `json:"scheduledAt"`
	NoSchedule          bool                      `json:"noSchedule"`
	ImplementedAtString string                    `json:"implementedAtString"`
	ImplementedAt       time.Time                 `json:"implementedAt"`
	Status              valueobject.MeetingStatus `json:"status"`
	Template            TemplateOutput            `json:"template"`
	Pairing             PairingOutput             `json:"pairing"`
}
