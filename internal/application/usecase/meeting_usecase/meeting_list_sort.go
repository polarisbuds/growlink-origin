package meeting_usecase

import (
	"slices"
	"time"

	"growlink/internal/domain/entity"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

func meetingImplementedAtTime(m entity.Meeting) time.Time {
	if m.ImplementedAt == nil {
		return time.Time{}
	}
	return *m.ImplementedAt
}

func mentorNameOfMeeting(m entity.Meeting) string {
	if m.Pairing == nil || m.Pairing.Mentor == nil {
		return ""
	}
	return m.Pairing.Mentor.Name
}

func menteeNameOfMeeting(m entity.Meeting) string {
	if m.Pairing == nil || m.Pairing.Mentee == nil {
		return ""
	}
	return m.Pairing.Mentee.Name
}

func viewerIsMentee(m entity.Meeting, userID uint) bool {
	if m.Pairing == nil {
		return false
	}
	return m.Pairing.MenteeID == userID
}

func viewerIsMentor(m entity.Meeting, userID uint) bool {
	if m.Pairing == nil {
		return false
	}
	return m.Pairing.MentorID == userID
}

func compareImplementedAtTime(a, b time.Time, desc bool) int {
	aZero := a.IsZero()
	bZero := b.IsZero()
	if aZero && bZero {
		return 0
	}
	if aZero {
		if desc {
			return 1
		}
		return -1
	}
	if bZero {
		if desc {
			return -1
		}
		return 1
	}
	if desc {
		if a.After(b) {
			return -1
		}
		if a.Before(b) {
			return 1
		}
		return 0
	}
	if a.Before(b) {
		return -1
	}
	if a.After(b) {
		return 1
	}
	return 0
}

func compareBoolFirst(a, b bool) int {
	if a == b {
		return 0
	}
	if a {
		return -1
	}
	return 1
}

func compareIDDesc(aID, bID uint) int {
	if aID > bID {
		return -1
	}
	if aID < bID {
		return 1
	}
	return 0
}

func sortInvolvedMeetings(meetings []entity.Meeting, userID uint) {
	coll := collate.New(language.Japanese)
	slices.SortFunc(meetings, func(a, b entity.Meeting) int {
		if c := compareImplementedAtTime(meetingImplementedAtTime(a), meetingImplementedAtTime(b), true); c != 0 {
			return c
		}
		if c := compareBoolFirst(viewerIsMentee(a, userID), viewerIsMentee(b, userID)); c != 0 {
			return c
		}
		if c := coll.CompareString(mentorNameOfMeeting(a), mentorNameOfMeeting(b)); c != 0 {
			return c
		}
		if c := compareBoolFirst(viewerIsMentor(a, userID), viewerIsMentor(b, userID)); c != 0 {
			return c
		}
		if c := coll.CompareString(menteeNameOfMeeting(a), menteeNameOfMeeting(b)); c != 0 {
			return c
		}
		return compareIDDesc(a.ID, b.ID)
	})
}
