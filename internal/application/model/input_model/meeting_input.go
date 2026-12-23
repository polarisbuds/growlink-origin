package inputmodel

import (
	"growlink/internal/domain/valueobject"
	"time"
)

type MeetingInput struct {
	ScheduledAt   time.Time                 `json:"scheduledAt"`
	Status        valueobject.MeetingStatus `json:"status"`
	TemplateID    uint                      `json:"templateId"`
	PairingID     uint                      `json:"pairingId"`
}
