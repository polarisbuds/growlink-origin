package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	osExecutable = os.Executable
	osGetwd      = os.Getwd
)

func GetAbsoluteTargetDir(folderName string) (string, error) {
	if filepath.IsAbs(folderName) {
		return folderName, nil
	}

	// 実行ファイルの絶対パスを取得
	exePath, err := osExecutable()
	if err != nil {
		return "", fmt.Errorf("実行ファイルのパス取得に失敗: %w", err)
	}

	exeDir := filepath.Dir(exePath)

	// go run で実行されているか判定
	isGoRun := strings.Contains(exePath, "go-build") || strings.Contains(exeDir, os.TempDir())

	if isGoRun { // 開発環境実装時
		baseDir, err := osGetwd()
		if err != nil {
			return "", fmt.Errorf("カレントディレクトリの取得に失敗: %w", err)
		}
		return filepath.Join(baseDir, folderName), nil
	}

	return filepath.Join(exeDir, folderName), nil
}
