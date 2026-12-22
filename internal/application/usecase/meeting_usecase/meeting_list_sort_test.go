package meeting_usecase

import (
	"testing"
	"time"

	"growlink/internal/domain/entity"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const viewerUserID uint = 42

func pairingForSort(id, mentorID, menteeID uint, mentorName, menteeName string) *entity.Pairing {
	return &entity.Pairing{
		Model:    gorm.Model{ID: id},
		UUID:     uuid.New(),
		MentorID: mentorID,
		MenteeID: menteeID,
		Mentor:   &entity.User{Model: gorm.Model{ID: mentorID}, Name: mentorName},
		Mentee:   &entity.User{Model: gorm.Model{ID: menteeID}, Name: menteeName},
	}
}

func meetingForSort(id uint, at *time.Time, pairing *entity.Pairing) entity.Meeting {
	m := entity.Meeting{
		Model:     gorm.Model{ID: id},
		UUID:      uuid.New(),
		PairingID: pairing.ID,
		Pairing:   pairing,
	}
	if at != nil {
		m.ScheduledAt = *at
	}
	return m
}

func TestSortInvolvedMeetings_DateDescAndZeroLast(t *testing.T) {
	d1 := time.Date(2025, 1, 10, 12, 0, 0, 0, time.UTC)
	d2 := time.Date(2025, 1, 5, 12, 0, 0, 0, time.UTC)
	p := pairingForSort(1, 1, viewerUserID, "m", "v")
	list := []entity.Meeting{
		meetingForSort(1, nil, p),
		meetingForSort(2, &d2, p),
		meetingForSort(3, &d1, p),
	}
	sortInvolvedMeetings(list, viewerUserID)
	require.Equal(t, uint(3), list[0].ID)
	require.Equal(t, uint(2), list[1].ID)
	require.Equal(t, uint(1), list[2].ID)
}

func TestSortInvolvedMeetings_SameDateMenteeBeforeMentor(t *testing.T) {
	d := time.Date(2025, 1, 10, 12, 0, 0, 0, time.UTC)
	asMentee := pairingForSort(1, 10, viewerUserID, "alpha", "viewer")
	asMentor := pairingForSort(2, viewerUserID, 20, "viewer", "zeta")
	list := []entity.Meeting{
		meetingForSort(1, &d, asMentor),
		meetingForSort(2, &d, asMentee),
	}
	sortInvolvedMeetings(list, viewerUserID)
	require.Equal(t, uint(2), list[0].ID)
	require.Equal(t, uint(1), list[1].ID)
}

func TestSortInvolvedMeetings_SameDateAsMenteeByMentorNameAsc(t *testing.T) {
	d := time.Date(2025, 1, 10, 12, 0, 0, 0, time.UTC)
	p1 := pairingForSort(1, 10, viewerUserID, "alpha", "viewer")
	p2 := pairingForSort(2, 11, viewerUserID, "beta", "viewer")
	list := []entity.Meeting{
		meetingForSort(2, &d, p2),
		meetingForSort(1, &d, p1),
	}
	sortInvolvedMeetings(list, viewerUserID)
	require.Equal(t, uint(1), list[0].ID)
	require.Equal(t, uint(2), list[1].ID)
}

func TestSortInvolvedMeetings_SameDateAsMentorByMenteeNameAsc(t *testing.T) {
	d := time.Date(2025, 1, 10, 12, 0, 0, 0, time.UTC)
	p1 := pairingForSort(1, viewerUserID, 30, "viewer", "alpha")
	p2 := pairingForSort(2, viewerUserID, 31, "viewer", "beta")
	list := []entity.Meeting{
		meetingForSort(2, &d, p2),
		meetingForSort(1, &d, p1),
	}
	sortInvolvedMeetings(list, viewerUserID)
	require.Equal(t, uint(1), list[0].ID)
	require.Equal(t, uint(2), list[1].ID)
}

func TestSortInvolvedMeetings_TieBreakByIDDESC(t *testing.T) {
	d := time.Date(2025, 1, 10, 12, 0, 0, 0, time.UTC)
	p := pairingForSort(1, 10, viewerUserID, "same", "viewer")
	list := []entity.Meeting{
		meetingForSort(10, &d, p),
		meetingForSort(20, &d, p),
	}
	sortInvolvedMeetings(list, viewerUserID)
	require.Equal(t, uint(20), list[0].ID)
	require.Equal(t, uint(10), list[1].ID)
}
