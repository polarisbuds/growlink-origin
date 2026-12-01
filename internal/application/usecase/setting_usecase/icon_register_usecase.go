package setting_usecase

import (
	"context"
	"fmt"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"
	"io"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type IconRegisterUsecase struct {
	uploadFileRepository repository_interface.UploadFileRepository
	userRepository       repository_interface.UserRepository
}

func NewIconRegisterUsecase(
	fileRepo repository_interface.UploadFileRepository,
	userRepo repository_interface.UserRepository) *IconRegisterUsecase {
	return &IconRegisterUsecase{
		uploadFileRepository: fileRepo,
		userRepository:       userRepo,
	}
}

func (uc *IconRegisterUsecase) RegistIcon(userID uint, name string, content io.Reader) (err error) {
	const op = "setting_usecase.RegistIcon"
	done := logutils.Begin(context.Background(), logutils.LayerUsecase, op,
		slog.Uint64("user_id", uint64(userID)),
	)
	defer func() {
		done(err)
	}()
	user, err := uc.userRepository.GetByID(userID)
	if err != nil {
		return fmt.Errorf("ユーザアイコンのアップロードで存在しないユーザIDが指定されました: %w", err)
	}

	iconName := strings.Builder{}
	iconName.WriteString(uuid.NewString())
	ext := filepath.Ext(name)
	if !strings.HasPrefix(ext, ".") {
		iconName.WriteString(".")
	}
	iconName.WriteString(ext)
	filename := iconName.String()

	var oldFilename *string
	if user.ImageURI != nil {
		old := *user.ImageURI
		oldFilename = &old
	}

	if err = uc.uploadFileRepository.NewFile(filename, content); err != nil {
		return fmt.Errorf("ユーザアイコンの新規作成処理に失敗しました: %w", err)
	}

	user.ImageURI = &filename
	if err = uc.userRepository.UpdateByID(user); err != nil {
		return fmt.Errorf("ユーザデータの更新（ユーザアイコン）に失敗しました: %w", err)
	}

	if oldFilename != nil && *oldFilename != filename {
		name := *oldFilename
		slog.Info("古いユーザアイコンの削除を実施します。",
			slog.String("filename", name),
			slog.Uint64("user_id", uint64(userID)),
			slog.String("user_uuid", user.UUID.String()),
		)

		isExists, err := uc.uploadFileRepository.Exists(name)
		if err != nil {
			return fmt.Errorf("アップロード済みのイメージファイルの存在チェックに失敗しました: %w", err)
		}
		if isExists {
			if err = uc.uploadFileRepository.DeleteFile(name); err != nil {
				return fmt.Errorf("アップロード済みのイメージファイルの削除に失敗しました: %w", err)
			}
		}
	}

	return nil
}
