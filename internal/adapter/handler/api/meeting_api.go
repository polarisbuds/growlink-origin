package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"growlink/internal/adapter/handler/authctx"
	outputmodel "growlink/internal/application/model/output_model"
	meeting_usecase "growlink/internal/application/usecase/meeting_usecase"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func (h *Handler) GetMeeting(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	claims := authctx.Claims(c)
	var viewerID uint
	var authority, systemRole any
	if claims != nil {
		viewerID = claims.UserID
		authority = claims.Authority
		systemRole = claims.SystemRole
	}
	detail, err := h.deps.Meeting.API.GetMeetingDetail(
		id,
		viewerID,
		authority,
		systemRole,
		authctx.CanModify,
	)
	if err != nil {
		if errors.Is(err, meeting_usecase.ErrMeetingNotFound) {
			return writeAPIError(c, http.StatusNotFound, MsgNotFound)
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]any{
		"uuid":                  detail.MeetingUUID,
		"meeting":               detail.Meeting,
		"answers":               detail.Answers,
		"topics":                detail.Topics,
		"meetingComments":       detail.Comments,
		"canEdit":               detail.Flags.CanEdit,
		"viewerRole":            detail.Flags.ViewerRole,
		"canWriteAnswers":       detail.Flags.CanWriteAnswers,
		"canWriteTopicComments": detail.Flags.CanWriteTopicComments,
		"canEditSharers":        detail.Flags.CanEditSharers,
		"sharers":               detail.Sharers,
	})
}

func meetingAPIError(c *echo.Context, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, meeting_usecase.ErrMeetingForbidden) || err.Error() == "forbidden" {
		return writeAPIError(c, http.StatusForbidden, MsgForbidden)
	}
	if errors.Is(err, meeting_usecase.ErrRequireAnswerNotAnswered) {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return writeAPIError(c, http.StatusNotFound, MsgNotFound)
	}
	if userFacingError(err, "") == MsgPairingNotFound {
		return writeAPIError(c, http.StatusBadRequest, MsgPairingNotFound)
	}
	return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
}

func (h *Handler) SaveDraft(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	meetingUUID, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	var req struct {
		Answers []outputmodel.AnswerOutput `json:"answers"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Meeting.API.SaveDraftByUUID(meetingUUID, claims.UserID, req.Answers); err != nil {
		return meetingAPIError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) SubmitMeeting(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	meetingUUID, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	var req struct {
		Answers []outputmodel.AnswerOutput `json:"answers"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Meeting.API.SubmitByUUID(meetingUUID, claims.UserID, req.Answers); err != nil {
		return meetingAPIError(c, err)
	}

	go h.deps.Lineworks.SendSubmitMsg(context.Background(), claims, meetingUUID)
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) CompleteMentorMeeting(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	meetingUUID, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	var req struct {
		Comments []meeting_usecase.MentorTopicCommentInput `json:"comments"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Meeting.API.CompleteMentorByUUID(meetingUUID, claims.UserID, req.Comments); err != nil {
		return meetingAPIError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) CancelSubmit(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	meetingUUID, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	if err := h.deps.Meeting.API.CancelSubmitByUUID(meetingUUID, claims.UserID); err != nil {
		return meetingAPIError(c, err)
	}

	go h.deps.Lineworks.SendCancelSubmittedMsg(context.Background(), claims, meetingUUID)
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) ClearMeetingImplementedAt(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	paramUUID, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	var req struct {
		UUID string `json:"uuid"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if req.UUID == "" {
		return writeAPIError(c, http.StatusBadRequest, MsgUUIDRequired)
	}
	reqUUID, err := uuid.Parse(req.UUID)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	if reqUUID != paramUUID {
		return writeAPIError(c, http.StatusBadRequest, MsgUUIDMismatch)
	}

	if err = h.deps.Management.MeetingUpdater.ClearImplementDateByUUIDs(
		[]uuid.UUID{paramUUID},
		claims.UserID,
		claims.SystemRole); err != nil {
		return meetingAPIError(c, err)
	}

	go h.deps.Lineworks.SendClearImplementedAtMsg(context.Background(), claims, paramUUID)
	return c.JSON(http.StatusOK, struct{}{})
}

func (h *Handler) UpdateMeetingImplementedAt(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	paramUUID, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	var req struct {
		UUID          string `json:"uuid"`
		ImplementedAt string `json:"implementedAt"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if req.UUID == "" {
		return writeAPIError(c, http.StatusBadRequest, MsgUUIDRequired)
	}
	reqUUID, err := uuid.Parse(req.UUID)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	if reqUUID != paramUUID {
		return writeAPIError(c, http.StatusBadRequest, MsgUUIDMismatch)
	}
	implementDate, ok := parseDateOnly(req.ImplementedAt)
	if !ok {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidImplemented)
	}
	updated, err := h.deps.Management.MeetingUpdater.ChangeImplementDateByUUID(
		paramUUID,
		claims.UserID,
		claims.SystemRole,
		implementDate,
	)
	if err != nil {
		return meetingAPIError(c, err)
	}

	go h.deps.Lineworks.SendChangeImplementedAtMsg(context.Background(), claims, paramUUID)
	return c.JSON(http.StatusOK, map[string]string{"implementedAt": updated.Format(time.DateOnly)})
}

func (h *Handler) UpdateMeetingSharers(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	id, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	var req struct {
		SharerUserUuids []string `json:"sharerUserUuids"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	sharers, err := h.deps.Management.MeetingUpdater.ReplaceSharersByMeetingUUID(
		id,
		claims.UserID,
		claims.SystemRole,
		req.SharerUserUuids,
	)
	if err != nil {
		return meetingAPIError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]any{"sharers": sharers})
}

func (h *Handler) ListMeetingSharerCandidates(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	id, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	query := strings.TrimSpace(c.QueryParam("q"))
	candidates, err := h.deps.Meeting.API.ListSharerCandidates(id, claims.UserID, claims.SystemRole, query)
	if err != nil {
		return meetingAPIError(c, err)
	}
	return c.JSON(http.StatusOK, candidates)
}

func (h *Handler) PostMeetingComment(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	id, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	var req struct {
		Content   string `json:"content"`
		IsLimited bool   `json:"isLimited"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := h.deps.Meeting.API.PostMeetingCommentByUUID(id, claims.UserID, req.Content, req.IsLimited); err != nil {
		return meetingAPIError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) PostAnswerComment(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req struct {
		AnswerUuid string `json:"answerUuid"`
		Content    string `json:"content"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if req.AnswerUuid == "" {
		return writeAPIError(c, http.StatusBadRequest, MsgAnswerUUIDRequired)
	}
	answerUUID, err := uuid.Parse(req.AnswerUuid)
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	if err := h.deps.Meeting.API.PostAnswerCommentByAnswerUUID(answerUUID, claims.UserID, req.Content); err != nil {
		if resp := apiUUIDResolveError(c, err); resp != nil {
			return resp
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) ListMeetingsAll(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	filter, page, dirDesc, err := parsePlanningMeetingsListQuery(c)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}

	out, err := h.deps.Planning.ListPlanningMeetingsPaged(
		claims.UserID,
		claims.Authority,
		authctx.SystemRole(c),
		filter,
		page,
		dirDesc,
	)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, out)
}
