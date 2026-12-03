package meeting_usecase

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	logutils "growlink/internal/shared/logUtils"

	"github.com/google/uuid"
)

type MentorTopicCommentInput struct {
	AnswerUUID string `json:"answerUuid"`
	Content    string `json:"content"`
}

type MentorMeetingCompleterUsecase struct {
	meetingRepo     repository_interface.MeetingRepository
	answerRepo      repository_interface.AnswerRepository
	answerCommenter *AnswerCommenterUsecase
}

func NewMentorMeetingCompleterUsecase(
	meetingRepo repository_interface.MeetingRepository,
	answerRepo repository_interface.AnswerRepository,
	answerCommenter *AnswerCommenterUsecase,
) *MentorMeetingCompleterUsecase {
	return &MentorMeetingCompleterUsecase{
		meetingRepo:     meetingRepo,
		answerRepo:      answerRepo,
		answerCommenter: answerCommenter,
	}
}

func (uc *MentorMeetingCompleterUsecase) Complete(
	meetingID, mentorUserID, menteeUserID uint,
	comments []MentorTopicCommentInput,
) (err error) {
	const op = "meeting_usecase.Complete"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("meeting_id", uint64(meetingID)),
		slog.Uint64("mentor_user_id", uint64(mentorUserID)),
		slog.Uint64("mentee_user_id", uint64(menteeUserID)),
	)
	defer func() {
		done(err)
	}()
	for _, item := range comments {
		if item.AnswerUUID == "" {
			continue
		}
		answerUUID, err := uuid.Parse(item.AnswerUUID)
		if err != nil {
			return fmt.Errorf("回答UUIDが不正です: %w", err)
		}
		answer, err := uc.answerRepo.GetByUUID(answerUUID)
		if err != nil {
			return fmt.Errorf("回答の取得に失敗しました: %w", err)
		}
		if answer == nil {
			return fmt.Errorf("回答が見つかりません")
		}
		if answer.MeetingID != meetingID {
			return fmt.Errorf("この面談の回答ではありません")
		}
		if answer.UserID != menteeUserID {
			return fmt.Errorf("メンティーの回答ではありません")
		}
		if err = uc.answerCommenter.SaveComment(answer.ID, mentorUserID, item.Content); err != nil {
			return err
		}
	}
	if err = uc.meetingRepo.UpdateStatus(meetingID, valueobject.MeetingStatusDone); err != nil {
		return fmt.Errorf("面談の完了更新に失敗しました: %w", err)
	}
	if err = uc.meetingRepo.UpdateImplementDate(meetingID, time.Now()); err != nil {
		return fmt.Errorf("面談完了日の更新に失敗しました: %w", err)
	}
	return nil
}
