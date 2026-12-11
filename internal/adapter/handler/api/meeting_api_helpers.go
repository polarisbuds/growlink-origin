package api

import (
	"strings"

	"growlink/internal/application/converter"
	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	"growlink/internal/domain/valueobject"
)

func meetingViewerRole(meeting *entity.Meeting, viewerID uint) string {
	if meeting == nil || viewerID == 0 || meeting.Pairing == nil {
		return "viewer"
	}
	if meeting.Pairing.MentorID == viewerID {
		return "mentor"
	}
	if meeting.Pairing.MenteeID == viewerID {
		return "mentee"
	}
	return "viewer"
}

func canWriteMeetingAnswers(meeting *entity.Meeting, viewerID uint) bool {
	if meeting == nil || viewerID == 0 {
		return false
	}
	if meetingViewerRole(meeting, viewerID) != "mentee" {
		return false
	}
	return meeting.Status == valueobject.MeetingStatusPending ||
		meeting.Status == valueobject.MeetingStatusDraft
}

func canWriteTopicComments(meeting *entity.Meeting, viewerID uint) bool {
	if meeting == nil || viewerID == 0 {
		return false
	}
	if meetingViewerRole(meeting, viewerID) != "mentor" {
		return false
	}
	return meeting.Status == valueobject.MeetingStatusSubmitted
}

func canViewMeeting(meeting *entity.Meeting, viewerID uint) bool {
	if meeting == nil || viewerID == 0 {
		return false
	}
	switch meetingViewerRole(meeting, viewerID) {
	case "mentor", "mentee":
		return true
	}
	if meeting.Status != valueobject.MeetingStatusSubmitted &&
		meeting.Status != valueobject.MeetingStatusDone {
		return false
	}
	for _, s := range meeting.Sharers {
		if s.UserID == viewerID {
			return true
		}
	}
	return false
}

func canCancelMeetingSubmit(meeting *entity.Meeting, viewerID uint) bool {
	if meeting == nil || viewerID == 0 {
		return false
	}
	if meeting.Status != valueobject.MeetingStatusSubmitted {
		return false
	}
	return meetingViewerRole(meeting, viewerID) == "mentee"
}

func filterMeetingComments(meeting *entity.Meeting, viewerID uint) []outputmodel.MeetingCommentOutput {
	if meeting == nil || len(meeting.MeetingComments) == 0 {
		return nil
	}
	canViewLimited := canViewLimitedMeetingComments(meeting, viewerID)
	filtered := make([]entity.MeetingComment, len(meeting.MeetingComments))
	for idx, c := range meeting.MeetingComments {
		if c.IsLimited && !canViewLimited {
			continue
		}
		filtered[idx] = c
	}
	return converter.MeetingCommentEntitiesToOutputs(filtered)
}

func canViewLimitedMeetingComments(meeting *entity.Meeting, viewerID uint) bool {
	if viewerID == 0 {
		return false
	}
	if meeting.CreatedByUserID == viewerID {
		return true
	}
	if meeting.Pairing == nil {
		return false
	}
	if meeting.Pairing.MentorID == viewerID || meeting.Pairing.MenteeID == viewerID {
		return true
	}
	return false
}

func userMatchesSharerQuery(u entity.User, q string) bool {
	if q == "" {
		return true
	}
	q = strings.ToLower(q)
	if strings.Contains(strings.ToLower(u.Name), q) {
		return true
	}
	if strings.Contains(strings.ToLower(u.Email), q) {
		return true
	}
	return false
}
