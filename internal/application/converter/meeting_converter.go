package converter

import (
	inputmodel "growlink/internal/application/model/input_model"
	outputmodel "growlink/internal/application/model/output_model"
	"growlink/internal/domain/entity"
	"growlink/internal/shared/utils"
	"time"
)

func MeetingInputToEntity(in inputmodel.MeetingInput) *entity.Meeting {
	meeting := &entity.Meeting{
		Status:     in.Status,
		TemplateID: in.TemplateID,
		PairingID:  in.PairingID,
	}
	if !in.ScheduledAt.IsZero() {
		meeting.ScheduledAt = utils.NormalizeScheduledAt(in.ScheduledAt)
	}
	return meeting
}

const JP_DATE_FORMAT = "2006年01月02日"
const JP_DATE_FORMAT_NO_SCHEDULE = "2006年01月(未定)"

func meetingIsNoSchedule(d time.Time) bool {
	if d.IsZero() {
		return false
	}
	var (
		day, hour, minute = d.Day(), d.Hour(), d.Minute()
	)
	return day == 1 && hour == 0 && minute == 0
}

func MeetingEntityToOutput(e entity.Meeting) outputmodel.MeetingOutput {
	out := outputmodel.MeetingOutput{
		ID:     e.ID,
		UUID:   e.UUID.String(),
		Status: e.Status,
	}
	if !e.ScheduledAt.IsZero() {
		out.ScheduledAt = e.ScheduledAt
		if meetingIsNoSchedule(e.ScheduledAt) {
			out.NoSchedule = true
			out.ScheduledAtString = e.ScheduledAt.In(time.Local).Format(JP_DATE_FORMAT_NO_SCHEDULE)
		} else {
			out.ScheduledAtString = e.ScheduledAt.In(time.Local).Format(JP_DATE_FORMAT)
		}
	}
	if e.ImplementedAt != nil {
		out.ImplementedAt = *e.ImplementedAt
		out.ImplementedAtString = e.ImplementedAt.In(time.Local).Format(JP_DATE_FORMAT)
	}
	if e.Template != nil {
		out.Template = TemplateEntityToOutput(*e.Template)
	} else if e.TemplateID != 0 {
		out.Template = outputmodel.TemplateOutput{ID: e.TemplateID}
	}
	if e.Pairing != nil {
		out.Pairing = PairingEntityToOutput(*e.Pairing)
	} else if e.PairingID != 0 {
		out.Pairing = outputmodel.PairingOutput{ID: e.PairingID}
	}
	return out
}

func MeetingEntityToOutputPtr(e *entity.Meeting) *outputmodel.MeetingOutput {
	if e == nil {
		return nil
	}
	out := MeetingEntityToOutput(*e)
	return &out
}

func MeetingEntitiesToOutputs(es []entity.Meeting) []outputmodel.MeetingOutput {
	outputs := make([]outputmodel.MeetingOutput, len(es))
	for i, e := range es {
		outputs[i] = MeetingEntityToOutput(e)
	}
	return outputs
}
