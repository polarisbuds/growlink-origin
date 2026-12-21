package api

import (
	"context"
	"errors"
	"net/http"

	"growlink/internal/adapter/handler/authctx"
	planning_usecase "growlink/internal/application/usecase/planning_usecase"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func planningBulkError(c *echo.Context, err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, planning_usecase.ErrMeetingBulkEmpty):
		return writeAPIError(c, http.StatusBadRequest, MsgMeetingsRequired)
	case errors.Is(err, planning_usecase.ErrMeetingBulkNotFound), errors.Is(err, gorm.ErrRecordNotFound):
		return writeAPIError(c, http.StatusNotFound, MsgNotFound)
	case errors.Is(err, planning_usecase.ErrMeetingBulkForbidden):
		return writeAPIError(c, http.StatusForbidden, MsgForbidden)
	case errors.Is(err, planning_usecase.ErrMeetingBulkInvalidStatus):
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidStatus)
	default:
		if err.Error() == "forbidden" {
			return writeAPIError(c, http.StatusForbidden, MsgForbidden)
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
}

func (h *Handler) BulkMeetingsChangeTemplate(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req struct {
		MeetingUUIDs []string `json:"meetingUuids"`
		TemplateUUID string   `json:"templateUuid"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	meetingUUIDs, err := planning_usecase.ParseMeetingUUIDStrings(req.MeetingUUIDs)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	templateUUID, err := uuid.Parse(req.TemplateUUID)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidTemplateID)
	}
	tpl, err := h.deps.Management.Template.GetTemplateByUUID(templateUUID)
	if err != nil {
		return planningBulkError(c, err)
	}
	if err := h.deps.Planning.BulkChangeTemplate(
		claims.UserID,
		claims.Authority,
		claims.SystemRole,
		meetingUUIDs,
		tpl.ID,
	); err != nil {
		return planningBulkError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) BulkMeetingsReplaceSharers(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req struct {
		MeetingUUIDs    []string `json:"meetingUuids"`
		SharerUserUUIDs []string `json:"sharerUserUuids"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	meetingUUIDs, err := planning_usecase.ParseMeetingUUIDStrings(req.MeetingUUIDs)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	sharerIDs, err := h.deps.Planning.ResolveSharerUserIDs(req.SharerUserUUIDs)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	if err := h.deps.Planning.BulkReplaceSharers(
		claims.UserID,
		claims.Authority,
		claims.SystemRole,
		meetingUUIDs,
		sharerIDs,
	); err != nil {
		return planningBulkError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) BulkMeetingsChangeImplementedAt(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req struct {
		MeetingUUIDs  []string `json:"meetingUuids"`
		ImplementedAt string   `json:"implementedAt"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	meetingUUIDs, err := planning_usecase.ParseMeetingUUIDStrings(req.MeetingUUIDs)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	implementDate, ok := parseDateOnly(req.ImplementedAt)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidImplemented)
	}
	updatedUUIDs, err := h.deps.Planning.BulkChangeImplementDate(
		claims.UserID,
		claims.Authority,
		claims.SystemRole,
		meetingUUIDs,
		implementDate,
	)
	if err != nil {
		return planningBulkError(c, err)
	}
	go func() {
		for _, id := range updatedUUIDs {
			h.deps.Lineworks.SendChangeImplementedAtMsg(context.Background(), claims, id)
		}
	}()
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) BulkMeetingsDelete(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req struct {
		MeetingUUIDs []string `json:"meetingUuids"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	meetingUUIDs, err := planning_usecase.ParseMeetingUUIDStrings(req.MeetingUUIDs)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	if err := h.deps.Planning.BulkDeleteMeetings(
		claims.UserID,
		claims.Authority,
		claims.SystemRole,
		meetingUUIDs,
	); err != nil {
		return planningBulkError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}
