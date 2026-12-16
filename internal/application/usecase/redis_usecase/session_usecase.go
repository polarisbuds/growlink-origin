package redis_usecase

import (
	"context"
	"encoding/json"
	"fmt"
	logutils "growlink/internal/shared/logUtils"
)

func getSession[T any](ctx context.Context, uuid string, get func(ctx context.Context, uuid string) ([]byte, error)) (*T, error) {
	valueBytes, err := get(ctx, uuid)
	if err != nil {
		logutils.Warn(ctx, layer, op+".getSession", "セッションの取得に失敗しました", "uuid", uuid, "err", err.Error())
		return nil, nil
	}
	if valueBytes == nil {
		return nil, nil
	}
	var session T
	if err = json.Unmarshal(valueBytes, &session); err != nil {
		return nil, fmt.Errorf("セッション値のアンマーシャルに失敗しました: %w", err)
	}
	return &session, nil
}