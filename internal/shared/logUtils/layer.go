package logutils

import (
	"context"
	"log/slog"
	"strings"
	"time"
)

const (
	LayerHandler    = "handler"
	LayerUsecase    = "usecase"
	LayerRepository = "repository"
)

func logger(ctx context.Context) *slog.Logger {
	rid := RequestIDFromContext(ctx)
	if rid == "" {
		return slog.Default()
	}
	return slog.Default().With(slog.String("request_id", rid))
}

func withBase(layer, op string, attrs []any) []any {
	out := []any{slog.String("layer", layer), slog.String("op", op)}
	return append(out, attrs...)
}

func Debug(ctx context.Context, layer, op, msg string, attrs ...any) {
	logger(ctx).Debug(msg, withBase(layer, op, attrs)...)
}

func Info(ctx context.Context, layer, op, msg string, attrs ...any) {
	logger(ctx).Info(msg, withBase(layer, op, attrs)...)
}

func Warn(ctx context.Context, layer, op, msg string, attrs ...any) {
	logger(ctx).Warn(msg, withBase(layer, op, attrs)...)
}

func Error(ctx context.Context, layer, op, msg string, attrs ...any) {
	logger(ctx).Error(msg, withBase(layer, op, attrs)...)
}

// DoneFunc は Begin が返すクロージャ。defer で呼び出し、返却 err を渡す。
type DoneFunc func(err error)

// Begin は処理開始を Info で記録し、呼び出し側が返す err に応じて処理終了または処理失敗を記録する。
func Begin(ctx context.Context, layer, op string, startAttrs ...any) DoneFunc {
	start := time.Now()
	Info(ctx, layer, op, "処理開始", startAttrs...)
	return func(err error) {
		elapsed := time.Since(start)
		if err != nil {
			attrs := make([]any, 0, 2+len(startAttrs))
			attrs = append(attrs, slog.String("err", err.Error()), slog.Duration("elapsed", elapsed))
			attrs = append(attrs, startAttrs...)
			Error(ctx, layer, op, "処理失敗", attrs...)
			return
		}
		attrs := make([]any, 0, 1+len(startAttrs))
		attrs = append(attrs, slog.Duration("elapsed", elapsed))
		attrs = append(attrs, startAttrs...)
		Info(ctx, layer, op, "処理終了", attrs...)
	}
}

// RequestIdentityAttrs はリクエストログへ操作者・面談・ペア・部署のUUIDを足す。
func RequestIdentityAttrs(operatorUUID, path, resourceUUID, departmentUUIDs, targetKind string) []any {
	attrs := make([]any, 0, 4)
	if operatorUUID != "" {
		attrs = append(attrs, slog.String("operator_uuid", operatorUUID))
	}
	if resourceUUID != "" {
		attrs = append(attrs, resourceUUIDAttr(path, resourceUUID, targetKind))
	}
	if departmentUUIDs != "" {
		attrs = append(attrs, slog.String("department_uuids", departmentUUIDs))
	}
	return attrs
}

func resourceUUIDAttr(path, resourceUUID, targetKind string) slog.Attr {
	switch {
	case strings.Contains(path, "/meetings/") || strings.Contains(path, "/meeting/"):
		return slog.String("meeting_uuid", resourceUUID)
	case strings.Contains(path, "/pairings/"):
		return slog.String("pairing_uuid", resourceUUID)
	case strings.Contains(path, "/departments/"):
		return slog.String("department_uuid", resourceUUID)
	case strings.Contains(path, "/progress/detail/") && targetKind == "department":
		return slog.String("department_uuid", resourceUUID)
	case strings.Contains(path, "/users/") || strings.Contains(path, "/avatar/"):
		return slog.String("user_uuid", resourceUUID)
	default:
		return slog.String("resource_uuid", resourceUUID)
	}
}
