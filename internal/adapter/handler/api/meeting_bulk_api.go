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
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "meetingUUIDs required"})
	case errors.Is(err, planning_usecase.ErrMeetingBulkNotFound), errors.Is(err, gorm.ErrRecordNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	case errors.Is(err, planning_usecase.ErrMeetingBulkForbidden):
		return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
	case errors.Is(err, planning_usecase.ErrMeetingBulkInvalidStatus):
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid status"})
	default:
		if err.Error() == "forbidden" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
}

func (h *Handler) BulkMeetingsChangeTemplate(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req struct {
		MeetingUUIDs []string `json:"meetingUuids"`
		TemplateUUID string   `json:"templateUuid"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	meetingUUIDs, err := planning_usecase.ParseMeetingUUIDStrings(req.MeetingUUIDs)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	templateUUID, err := uuid.Parse(req.TemplateUUID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid templateUuid"})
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
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req struct {
		MeetingUUIDs    []string `json:"meetingUuids"`
		SharerUserUUIDs []string `json:"sharerUserUuids"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	meetingUUIDs, err := planning_usecase.ParseMeetingUUIDStrings(req.MeetingUUIDs)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	sharerIDs, err := h.deps.Planning.ResolveSharerUserIDs(req.SharerUserUUIDs)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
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
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req struct {
		MeetingUUIDs  []string `json:"meetingUuids"`
		ImplementedAt string   `json:"implementedAt"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	meetingUUIDs, err := planning_usecase.ParseMeetingUUIDStrings(req.MeetingUUIDs)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	implementDate, ok := parseDateOnly(req.ImplementedAt)
	if !ok {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid implementedAt"})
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
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req struct {
		MeetingUUIDs []string `json:"meetingUuids"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	meetingUUIDs, err := planning_usecase.ParseMeetingUUIDStrings(req.MeetingUUIDs)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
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
