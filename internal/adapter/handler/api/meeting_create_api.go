package api

import (
	"context"
	"net/http"
	"time"

	"growlink/internal/adapter/handler/authctx"
	inputmodel "growlink/internal/application/model/input_model"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func parseDateOnly(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func (h *Handler) CreateMeeting(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req inputmodel.CreateMeetingInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.MeetingCreator.ResolveCreateMeetingInput(&req); err != nil {
		return apiUUIDResolveError(c, err)
	}
	implementDate, ok := parseDateOnly(req.ImplementedAt)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidImplemented)
	}
	outs, err := h.deps.Management.MeetingCreator.CreatePlannedMeetings(
		req.MentorID,
		req.TemplateID,
		req.MenteeIDs,
		implementDate,
		claims.UserID,
		req.SharerUserIDs,
	)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}

	meetingUUIDs := make([]uuid.UUID, len(outs))
	for idx, out := range outs {
		meetingUUIDs[idx], err = uuid.Parse(out.UUID)
		if err != nil {
			return writeAPIError(c, http.StatusInternalServerError, "ミーティングの作成に失敗しました")
		}
	}

	go h.deps.Lineworks.SendCreateMeetingMsgs(context.Background(), claims, meetingUUIDs)
	return c.JSON(http.StatusOK, map[string]any{"ok": "true", "count": len(outs)})
}

func (h *Handler) CreateMeetingByAll(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	canSpecify, err := h.deps.Planning.CanSpecifyPairMeeting(claims.UserID, claims.SystemRole, claims.Authority)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	if !canSpecify {
		return writeAPIError(c, http.StatusForbidden, MsgForbidden)
	}
	var req inputmodel.CreateMeetingByAllInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.MeetingCreator.ResolveCreateMeetingByAllInput(&req); err != nil {
		return apiUUIDResolveError(c, err)
	}
	implementDate, ok := parseDateOnly(req.ImplementedAt)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidImplemented)
	}
	outs, err := h.deps.Management.MeetingCreator.CreateMeetingByAll(req.TemplateID, implementDate, claims.UserID, req.SharerUserIDs, req.PairingIDs)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	meetingUUIDs := make([]uuid.UUID, len(outs))
	for idx, out := range outs {
		meetingUUIDs[idx], err = uuid.Parse(out.UUID)
		if err != nil {
			return writeAPIError(c, http.StatusInternalServerError, "ミーティングの作成に失敗しました")
		}
	}

	go h.deps.Lineworks.SendCreateMeetingMsgs(context.Background(), claims, meetingUUIDs)
	return c.JSON(http.StatusOK, map[string]any{"ok": "true", "count": len(outs)})
}

func (h *Handler) CreateMeetingMonth(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req inputmodel.CreateMeetingMonthlyInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.MeetingCreator.ResolveCreateMeetingMonthlyInput(&req); err != nil {
		return apiUUIDResolveError(c, err)
	}
	fromDate, ok := parseDateOnly(req.From)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidDateFrom)
	}
	toDate, ok := parseDateOnly(req.To)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidDateTo)
	}
	fromMonth := time.Date(fromDate.Year(), fromDate.Month(), 1, 0, 0, 0, 0, time.Local)
	toMonth := time.Date(toDate.Year(), toDate.Month(), 1, 0, 0, 0, 0, time.Local)
	if fromMonth.After(toMonth) {
		return writeAPIError(c, http.StatusBadRequest, MsgDateRangeInverted)
	}
	outs, err := h.deps.Management.MeetingCreator.CreateMeetingEveryMonth(
		req.MentorID,
		req.TemplateID,
		req.MenteeIDs,
		fromMonth,
		toMonth,
		claims.UserID,
		req.SharerUserIDs,
	)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	meetingUUIDs := make([]uuid.UUID, len(outs))
	for idx, out := range outs {
		meetingUUIDs[idx], err = uuid.Parse(out.UUID)
		if err != nil {
			return writeAPIError(c, http.StatusInternalServerError, "ミーティングの作成に失敗しました")
		}
	}

	go h.deps.Lineworks.SendCreateMeetingMsgs(context.Background(), claims, meetingUUIDs)
	return c.JSON(http.StatusOK, map[string]any{"ok": "true", "count": len(outs)})
}

func (h *Handler) CreateMeetingMonthly(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req inputmodel.CreateMeetingMonthlyInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.MeetingCreator.ResolveCreateMeetingMonthlyInput(&req); err != nil {
		return apiUUIDResolveError(c, err)
	}
	if req.Week < 1 || req.Week > 5 {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidWeek)
	}
	if req.Weekday < 0 || req.Weekday > 6 {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidWeekday)
	}
	fromDate, ok := parseDateOnly(req.From)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidDateFrom)
	}
	toDate, ok := parseDateOnly(req.To)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidDateTo)
	}
	fromMonth := time.Date(fromDate.Year(), fromDate.Month(), 1, 0, 0, 0, 0, fromDate.Location())
	toMonth := time.Date(toDate.Year(), toDate.Month(), 1, 0, 0, 0, 0, toDate.Location())
	if fromMonth.After(toMonth) {
		return writeAPIError(c, http.StatusBadRequest, MsgDateRangeInverted)
	}
	outs, err := h.deps.Management.MeetingCreator.CreateMeetingEveryMonthWeekday(
		req.MentorID,
		req.TemplateID,
		req.MenteeIDs,
		fromDate,
		toDate,
		req.Week,
		time.Weekday(req.Weekday),
		claims.UserID,
		req.SharerUserIDs,
	)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	meetingUUIDs := make([]uuid.UUID, len(outs))
	for idx, out := range outs {
		meetingUUIDs[idx], err = uuid.Parse(out.UUID)
		if err != nil {
			return writeAPIError(c, http.StatusInternalServerError, "ミーティングの作成に失敗しました")
		}
	}

	go h.deps.Lineworks.SendCreateMeetingMsgs(context.Background(), claims, meetingUUIDs)
	return c.JSON(http.StatusOK, map[string]any{"ok": "true", "count": len(outs)})
}

func (h *Handler) CreateMeetingMonthByPairings(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	canSpecify, err := h.deps.Planning.CanSpecifyPairMeeting(claims.UserID, claims.SystemRole, claims.Authority)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	if !canSpecify {
		return writeAPIError(c, http.StatusForbidden, MsgForbidden)
	}
	var req inputmodel.CreateMeetingMonthlyByPairingsInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.MeetingCreator.ResolveCreateMeetingMonthlyByPairingsInput(&req); err != nil {
		return apiUUIDResolveError(c, err)
	}
	fromDate, ok := parseDateOnly(req.From)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidDateFrom)
	}
	toDate, ok := parseDateOnly(req.To)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidDateTo)
	}
	fromMonth := time.Date(fromDate.Year(), fromDate.Month(), 1, 0, 0, 0, 0, fromDate.Location())
	toMonth := time.Date(toDate.Year(), toDate.Month(), 1, 0, 0, 0, 0, toDate.Location())
	if fromMonth.After(toMonth) {
		return writeAPIError(c, http.StatusBadRequest, MsgDateRangeInverted)
	}
	outs, err := h.deps.Management.MeetingCreator.CreateMeetingEveryMonthByPairings(
		req.TemplateID,
		fromDate,
		toDate,
		claims.UserID,
		req.SharerUserIDs,
		req.PairingIDs,
	)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	meetingUUIDs := make([]uuid.UUID, len(outs))
	for idx, out := range outs {
		meetingUUIDs[idx], err = uuid.Parse(out.UUID)
		if err != nil {
			return writeAPIError(c, http.StatusInternalServerError, "ミーティングの作成に失敗しました")
		}
	}

	go h.deps.Lineworks.SendCreateMeetingMsgs(context.Background(), claims, meetingUUIDs)

	return c.JSON(http.StatusOK, map[string]any{"ok": "true", "count": len(outs)})
}

func (h *Handler) CreateMeetingMonthlyByPairings(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	canSpecify, err := h.deps.Planning.CanSpecifyPairMeeting(claims.UserID, claims.SystemRole, claims.Authority)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	if !canSpecify {
		return writeAPIError(c, http.StatusForbidden, MsgForbidden)
	}
	var req inputmodel.CreateMeetingMonthlyByPairingsInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Management.MeetingCreator.ResolveCreateMeetingMonthlyByPairingsInput(&req); err != nil {
		return apiUUIDResolveError(c, err)
	}
	if req.Week < 1 || req.Week > 5 {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidWeek)
	}
	if req.Weekday < 0 || req.Weekday > 6 {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidWeekday)
	}
	fromDate, ok := parseDateOnly(req.From)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidDateFrom)
	}
	toDate, ok := parseDateOnly(req.To)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidDateTo)
	}
	fromMonth := time.Date(fromDate.Year(), fromDate.Month(), 1, 0, 0, 0, 0, fromDate.Location())
	toMonth := time.Date(toDate.Year(), toDate.Month(), 1, 0, 0, 0, 0, toDate.Location())
	if fromMonth.After(toMonth) {
		return writeAPIError(c, http.StatusBadRequest, MsgDateRangeInverted)
	}
	outs, err := h.deps.Management.MeetingCreator.CreateMeetingEveryMonthWeedayByPairings(
		req.TemplateID,
		fromDate,
		toDate,
		req.Week,
		time.Weekday(req.Weekday),
		claims.UserID,
		req.SharerUserIDs,
		req.PairingIDs,
	)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	meetingUUIDs := make([]uuid.UUID, len(outs))
	for idx, out := range outs {
		meetingUUIDs[idx], err = uuid.Parse(out.UUID)
		if err != nil {
			return writeAPIError(c, http.StatusInternalServerError, "ミーティングの作成に失敗しました")
		}
	}

	go h.deps.Lineworks.SendCreateMeetingMsgs(context.Background(), claims, meetingUUIDs)

	return c.JSON(http.StatusOK, map[string]any{"ok": "true", "count": len(outs)})
}
