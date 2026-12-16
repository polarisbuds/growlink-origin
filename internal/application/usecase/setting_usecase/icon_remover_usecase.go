package setting_usecase

import (
	"context"
	"fmt"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"

	"github.com/google/uuid"
)

type IconRemoverUsecase struct {
	uploadFileRepository repository_interface.UploadFileRepository
	userRepository       repository_interface.UserRepository
}

func NewIconRemoverUsecase(
	fileRepo repository_interface.UploadFileRepository,
	userRepo repository_interface.UserRepository) *IconRemoverUsecase {
	return &IconRemoverUsecase{
		uploadFileRepository: fileRepo,
		userRepository:       userRepo,
	}
}

func (uc *IconRemoverUsecase) RemoveIconByUserID(userID uint) (err error) {
	const op = "setting_usecase.RemoveIcon"
	ctx := context.Background()
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
	)
	defer func() {
		done(err)
	}()
	user, err := uc.userRepository.GetByID(userID)
	if err != nil {
		return fmt.Errorf("ユーザアイコンの削除処理で存在しないユーザIDが指定されました: %w", err)
	}

	if err := uc.remoevIcon(ctx, op, user); err != nil {
		return fmt.Errorf("ユーザアイコンの削除に失敗しました: %w", err)
	}

	if err := uc.userRepository.UpdateColumns(user.ID, map[string]any{"image_uri": nil}); err != nil {
		return fmt.Errorf("ユーザアイコンの削除後のカラム更新に失敗しました: %w", err)
	}

	return nil
}

func (uc *IconRemoverUsecase) RemoveIconByUserUUID(userUUIDStr string) (err error) {
	const op = "setting_usecase.RemoveIcon"
	ctx := context.Background()
	done := logutils.Begin(ctx, logutils.LayerUsecase, op,
		slog.String("user_uuid", userUUIDStr),
	)
	defer func() {
		done(err)
	}()

	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		return fmt.Errorf("ユーザUUIDのパース処理に失敗しました: %w", err)
	}

	user, err := uc.userRepository.GetDeleteUserByUUID(userUUID)
	if err != nil {
		return fmt.Errorf("ユーザアイコンの削除処理で存在しない削除済みユーザUUIDが指定されました: %w", err)
	}

	if err := uc.remoevIcon(ctx, op, user); err != nil {
		return fmt.Errorf("ユーザアイコンの削除に失敗しました: %w", err)
	}

	if err := uc.userRepository.ClearDeletedUserImageURI(user.ID); err != nil {
		return fmt.Errorf("ユーザアイコンの削除後のカラム更新に失敗しました: %w", err)
	}

	return nil
}

func (uc *IconRemoverUsecase) remoevIcon(ctx context.Context, op string, user *entity.User) error {
	if filename := user.ImageURI; filename != nil {
		name := *filename
		logutils.Info(ctx, logutils.LayerUsecase, op, "ユーザアイコンの削除を実施します。",
			slog.String("filename", name),
			slog.Uint64("user_id", uint64(user.ID)),
			slog.String("user_uuid", user.UUID.String()),
		)

		isExists, err := uc.uploadFileRepository.Exists(name)
		if err != nil {
			return fmt.Errorf("削除対象のイメージファイルの存在チェックに失敗しました: %w", err)
		}
		if isExists {
			if err = uc.uploadFileRepository.DeleteFile(name); err != nil {
				return fmt.Errorf("削除対象のイメージファイルの削除に失敗しました: %w", err)
			}
		}
	}

	return nil
}
