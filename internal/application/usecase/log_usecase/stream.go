package log_usecase

import (
	"context"
	"fmt"
	"io"

	"github.com/yeka/zip"
)

func (uc *LogUsecase) streamZip(ctx context.Context, writer io.Writer, flush func(), names []string, password string) error {
	zipWriter := zip.NewWriter(writer)
	for i := range names {
		if err := ctx.Err(); err != nil {
			_ = zipWriter.Close()
			return err
		}
		if err := uc.writeZipEntry(ctx, zipWriter, names[i], password); err != nil {
			_ = zipWriter.Close()
			return err
		}
		if flush != nil {
			flush()
		}
	}
	if err := zipWriter.Close(); err != nil {
		return fmt.Errorf("Zipファイルの終了処理に失敗しました: %w", err)
	}
	return nil
}

func (uc *LogUsecase) writeZipEntry(ctx context.Context, zipWriter *zip.Writer, name, password string) error {
	rc, err := uc.logRepository.Open(ctx, name)
	if err != nil {
		return err
	}
	defer rc.Close()

	zipFile, err := zipWriter.Encrypt(name, password, zip.AES256Encryption)
	if err != nil {
		return fmt.Errorf("暗号化Zipファイルの生成に失敗しました: %w", err)
	}
	if _, err := io.Copy(zipFile, rc); err != nil {
		return fmt.Errorf("ログファイルの圧縮に失敗しました: %w", err)
	}
	return nil
}
