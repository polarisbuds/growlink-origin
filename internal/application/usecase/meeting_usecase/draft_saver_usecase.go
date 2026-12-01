package meeting_usecase

import (
	"context"
	"fmt"
	"log/slog"

	"growlink/internal/application/converter"
	outputmodel "growlink/internal/application/model/output_model"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	logutils "growlink/internal/shared/logUtils"
)

type DraftSaverUsecase struct {
	meetingRepo repository_interface.MeetingRepository
	answerRepo  repository_interface.AnswerRepository
}

func NewDraftSaverUsecase(meetingRepo repository_interface.MeetingRepository, answerRepo repository_interface.AnswerRepository) *DraftSaverUsecase {
	return &DraftSaverUsecase{
		meetingRepo: meetingRepo,
		answerRepo:  answerRepo,
	}
}

func (uc *DraftSaverUsecase) SaveDraft(meetingID uint, answers []outputmodel.AnswerOutput, keepMeetingStatus bool) (err error) {
	const op = "meeting_usecase.SaveDraft"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("meeting_id", uint64(meetingID)),
	)
	defer func() {
		done(err)
	}()
	if _, err = uc.answerRepo.Submits(converter.AnswerOutputsToEntities(answers)); err != nil {
		return fmt.Errorf("回答の下書き保存に失敗しました: %w", err)
	}

	if keepMeetingStatus {
		return nil
	}

	if err = uc.meetingRepo.UpdateStatus(meetingID, valueobject.MeetingStatusDraft); err != nil {
		return fmt.Errorf("下書き保存へのステータス更新に失敗しました: %w", err)
	}
	return nil
}
