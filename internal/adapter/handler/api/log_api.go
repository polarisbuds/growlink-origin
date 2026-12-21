package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"growlink/internal/adapter/handler/authctx"
	"growlink/internal/application/usecase/log_usecase"

	"github.com/labstack/echo/v5"
)

func (h *Handler) ListLogDates(c *echo.Context) error {
	const op = "api.ListLogDates"
	dates, err := h.deps.Log.ListDates(requestCtx(c), splitLogTypes(c.QueryParam("types")))
	if err != nil {
		return writeLogError(c, op, err)
	}
	return c.JSON(http.StatusOK, map[string][]string{"dates": dates})
}

func (h *Handler) IssueLogDownload(c *echo.Context) error {
	const op = "api.IssueLogDownload"
	var req log_usecase.IssueInput
	if err := c.Bind(&req); err != nil {
		logHandlerWarn(requestCtx(c), op, "リクエスト不正", http.StatusBadRequest, handlerAttrs(c)...)
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	claims := authctx.Claims(c)
	result, err := h.deps.Log.Issue(requestCtx(c), claims.UUID, req)
	if err != nil {
		return writeLogError(c, op, err)
	}
	logHandlerInfo(requestCtx(c), op, "ログダウンロード発行", slog.String("user_uuid", claims.UUID), slog.String("filename", result.Filename))
	return c.JSON(http.StatusOK, result)
}

func (h *Handler) StreamLogDownload(c *echo.Context) error {
	const op = "api.StreamLogDownload"
	ctx := requestCtx(c)
	claims := authctx.Claims(c)
	key := c.Param("key")
	ticket, err := h.deps.Log.LookupTicket(ctx, key, claims.UUID)
	if err != nil {
		logHandlerWarn(ctx, op, "チケット照会失敗", http.StatusForbidden, append(handlerAttrs(c), slog.String("key", key))...)
		return writeAPIErrorFromErr(c, http.StatusForbidden, err, MsgForbidden)
	}

	res := c.Response()
	res.Header().Set("Content-Type", "application/zip")
	res.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", ticket.Filename))
	logHandlerInfo(ctx, op, "ログストリーム開始", slog.String("key", key), slog.String("filename", ticket.Filename))
	if err := h.deps.Log.Stream(ctx, res, func() { _ = http.NewResponseController(res).Flush() }, key, claims.UUID); err != nil {
		logHandlerWarn(ctx, op, "ログストリーム失敗", http.StatusInternalServerError, append(handlerAttrs(c), slog.String("err", err.Error()))...)
		return err
	}
	return nil
}

func splitLogTypes(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for i := range parts {
		part := strings.TrimSpace(parts[i])
		if part == "" {
			continue
		}
		out = append(out, part)
	}
	return out
}

func writeLogError(c *echo.Context, op string, err error) error {
	status := http.StatusInternalServerError
	if log_usecase.IsBadRequest(err) {
		status = http.StatusBadRequest
	} else if log_usecase.IsNotFound(err) {
		status = http.StatusNotFound
	}
	logHandlerWarn(requestCtx(c), op, "ログ取得失敗", status, append(handlerAttrs(c), slog.String("err", err.Error()))...)
	fallback := "ログの取得に失敗しました"
	if status == http.StatusBadRequest {
		fallback = MsgInvalidInput
	}
	if status == http.StatusNotFound {
		fallback = MsgNotFound
	}
	return writeAPIErrorFromErr(c, status, err, fallback)
}
