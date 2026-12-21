package api

import (
	"net/http"

	"growlink/internal/adapter/handler/authctx"

	"github.com/labstack/echo/v5"
)

func (h *Handler) ListInvolvedMeetings(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	target := c.QueryParam("target")
	if target == "" {
		target = "all"
	}
	switch target {
	case "all", "mentor", "mentee":
	default:
		return writeAPIError(c, http.StatusBadRequest, MsgMeetingListTarget)
	}

	list, err := h.deps.Meeting.List.ListInvolvedMeetings(claims.UserID, target)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, list)
}

func (h *Handler) ListSharedMeetings(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	list, err := h.deps.Meeting.List.ListSharedMeetings(claims.UserID)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, list)
}
