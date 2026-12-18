package api

import (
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

func canCancelMeetingSubmit(meeting *entity.Meeting, viewerID uint) bool {
	if meeting == nil || viewerID == 0 {
		return false
	}
	if meeting.Status != valueobject.MeetingStatusSubmitted {
		return false
	}
	return meetingViewerRole(meeting, viewerID) == "mentee"
}
