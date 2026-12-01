package meeting_usecase

import (
	"context"
	"fmt"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"
)

type AnswerCommenterUsecase struct {
	answerCommentRepo repository_interface.AnswerCommentRepository
}

func NewAnswerCommenterUsecase(answerCommentRepo repository_interface.AnswerCommentRepository) *AnswerCommenterUsecase {
	return &AnswerCommenterUsecase{
		answerCommentRepo: answerCommentRepo,
	}
}

func (uc *AnswerCommenterUsecase) GetComment(commentID uint) (ret0 *entity.AnswerComment, err error) {
	const op = "meeting_usecase.GetComment"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("comment_id", uint64(commentID)),
	)
	defer func() {
		done(err)
	}()
	comment, err := uc.answerCommentRepo.GetComment(commentID)
	if err != nil {
		return nil, fmt.Errorf("回答へのコメントの取得に失敗しました: %w", err)
	}
	if comment == nil {
		return nil, fmt.Errorf("回答へのコメントの取得に失敗しました: 指定されたコメントが存在しません")
	}
	return comment, nil
}

func (uc *AnswerCommenterUsecase) PostComment(answerID, userID uint, content string) (err error) {
	const op = "meeting_usecase.PostComment"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("answer_id", uint64(answerID)),
		slog.Uint64("user_id", uint64(userID)),
	)
	defer func() {
		done(err)
	}()
	return uc.SaveComment(answerID, userID, content)
}

func (uc *AnswerCommenterUsecase) SaveComment(answerID, userID uint, content string) (err error) {
	const op = "meeting_usecase.SaveComment"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("answer_id", uint64(answerID)),
		slog.Uint64("user_id", uint64(userID)),
	)
	defer func() {
		done(err)
	}()
	if userID == 0 {
		return fmt.Errorf("回答へのコメントの保存に失敗しました: ユーザIDが不正です")
	}
	existing, err := uc.answerCommentRepo.GetByAnswerID(answerID)
	if err != nil {
		return fmt.Errorf("回答へのコメントの保存に失敗しました: %w", err)
	}
	if existing != nil {
		if err = uc.answerCommentRepo.UpdateComment(existing.ID, content); err != nil {
			return fmt.Errorf("回答へのコメントの保存に失敗しました: %w", err)
		}
		return nil
	}
	if err = uc.answerCommentRepo.PostComment(&entity.AnswerComment{
		AnswerID: answerID,
		UserID:   userID,
		Content:  &content,
	}); err != nil {
		return fmt.Errorf("回答へのコメントの作成に失敗しました: %w", err)
	}
	return nil
}

func (uc *AnswerCommenterUsecase) EditComment(commentID uint, content string) (err error) {
	const op = "meeting_usecase.EditComment"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("comment_id", uint64(commentID)),
	)
	defer func() {
		done(err)
	}()
	if err = uc.answerCommentRepo.UpdateComment(commentID, content); err != nil {
		return fmt.Errorf("回答へのコメントの編集に失敗しました: %w", err)
	}
	return nil
}

func (uc *AnswerCommenterUsecase) DeleteComment(commentID uint) (err error) {
	const op = "meeting_usecase.DeleteComment"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("comment_id", uint64(commentID)),
	)
	defer func() {
		done(err)
	}()
	if err = uc.answerCommentRepo.DeleteComment(commentID); err != nil {
		return fmt.Errorf("回答へのコメントの削除に失敗しました: %w", err)
	}
	return nil
}
