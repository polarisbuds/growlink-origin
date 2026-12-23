package meeting_mng_usecase

import (
	"fmt"
	"time"

	meeting_usecase "growlink/internal/application/usecase/meeting_usecase"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
)

func (uc *MeetingUpdater) ChangeScheduledAtByUUID(
	meetingUUID uuid.UUID,
	viewerID uint,
	systemRole valueobject.SystemRole,
	scheduledAt time.Time,
) (time.Time, error) {
	meeting, err := uc.meetingRepo.GetByUUID(meetingUUID)
	if err != nil {
		return time.Time{}, err
	}
	if !meeting_usecase.CanEditMeetingScheduledAt(meeting, viewerID, systemRole) {
		return time.Time{}, fmt.Errorf("forbidden")
	}
	if err := uc.ChangeScheduledAt(meeting.ID, scheduledAt); err != nil {
		return time.Time{}, err
	}
	return scheduledAt, nil
}

func (uc *MeetingUpdater) ClearScheduledAtByUUIDs(
	meetingUUIDs []uuid.UUID,
	viewerID uint,
	systemRole valueobject.SystemRole,
) error {
	meetings, err := uc.meetingRepo.GetByUUIDs(meetingUUIDs)
	if err != nil {
		return err
	}
	meetingIDs := make([]uint, len(meetings))
	for idx, meeting := range meetings {
		if !meeting_usecase.CanEditMeetingScheduledAt(&meeting, viewerID, systemRole) {
			return fmt.Errorf("forbidden")
		}
		meetingIDs[idx] = meeting.ID
	}
	if err := uc.ClearScheduledAtByMeetingIDs(meetingIDs); err != nil {
		return err
	}
	return nil
}
