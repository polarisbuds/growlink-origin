package api

import (
	"context"
	"log/slog"

	"growlink/internal/adapter/handler/authctx"
	logutils "growlink/internal/shared/logUtils"

	"github.com/labstack/echo/v5"
)

func requestCtx(c *echo.Context) context.Context {
	return c.Request().Context()
}

func logHandlerWarn(ctx context.Context, op, msg string, httpStatus int, attrs ...any) {
	attrs = append(attrs, slog.Int("http_status", httpStatus))
	logutils.Warn(ctx, logutils.LayerHandler, op, msg, attrs...)
}

func logHandlerInfo(ctx context.Context, op, msg string, attrs ...any) {
	logutils.Info(ctx, logutils.LayerHandler, op, msg, attrs...)
}

func handlerAttrs(c *echo.Context) []any {
	req := c.Request()
	operatorUUID := ""
	if claims := authctx.Claims(c); claims != nil {
		operatorUUID = claims.UUID
	}
	attrs := []any{
		slog.String("method", req.Method),
		slog.String("path", req.URL.Path),
	}
	return append(attrs, logutils.RequestIdentityAttrs(
		operatorUUID,
		req.URL.Path,
		c.Param("uuid"),
		req.URL.Query().Get("departmentUuids"),
		req.URL.Query().Get("targetKind"),
	)...)
}
