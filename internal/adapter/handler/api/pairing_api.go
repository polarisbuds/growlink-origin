package api

import (
	"errors"
	"io"
	"net/http"

	"growlink/internal/adapter/handler/authctx"
	inputmodel "growlink/internal/application/model/input_model"
	pairing_mng_usecase "growlink/internal/application/usecase/management_usecase/pairing_management_usecase"
	planning_usecase "growlink/internal/application/usecase/planning_usecase"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func (h *Handler) ListPairings(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	systemRole := authctx.SystemRole(c)
	page, hasPage, err := parsePairingsListPage(c)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	filter, err := parsePlanningPairingsListFilter(c)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	if hasPage {
		out, err := h.deps.Planning.ListPairingsForManagementPaged(
			claims.UserID,
			claims.Authority,
			systemRole,
			filter,
			page,
		)
		if err != nil {
			return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
		}
		return c.JSON(http.StatusOK, out)
	}
	if pairingsListQueryHasFilters(c) || !planningPairingsFilterEmpty(filter) {
		list, err := h.deps.Planning.ListPairingsForManagementFiltered(
			claims.UserID,
			claims.Authority,
			systemRole,
			filter,
		)
		if err != nil {
			return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
		}
		return c.JSON(http.StatusOK, list)
	}
	list, err := h.deps.Planning.ListPairingsForManagement(claims.UserID, claims.Authority, systemRole)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, list)
}

func (h *Handler) ListPairingsForMeeting(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	list, err := h.deps.Planning.ListPairingsForMeeting(claims.UserID, claims.Authority, authctx.SystemRole(c))
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, list)
}

func (h *Handler) GetPairing(c *echo.Context) error {
	pairUUID, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	pair, err := h.deps.Management.Pairing.GetPairingByUUID(pairUUID)
	if err != nil {
		return writeAPIError(c, http.StatusNotFound, MsgNotFound)
	}
	return c.JSON(http.StatusOK, pair)
}

func (h *Handler) CreatePairing(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req inputmodel.PairingInput
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	if err := validatePairingInput(&req); err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}

	scope, err := h.deps.Planning.PairCreationScopeUserUUIDs(claims.UserID, claims.Authority, authctx.SystemRole(c))
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	if scope != nil {
		if len(scope) == 0 {
			return writeAPIError(c, http.StatusForbidden, MsgForbidden)
		}
		if !scope[req.MentorUuid] {
			return writeAPIError(c, http.StatusForbidden, MsgForbidden)
		}
		for _, target := range req.Targets {
			if !scope[target.TargetUuid] {
				return writeAPIError(c, http.StatusForbidden, MsgForbidden)
			}
		}
	}
	if err := h.deps.Management.PairingCreator.CreatePairingFromInput(req, claims.UserID); err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) ListPairingSharers(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	sharers, err := h.deps.Planning.ListPairingSharersByUUID(
		claims.UserID,
		claims.Authority,
		claims.SystemRole,
		c.Param("uuid"),
	)
	if err != nil {
		if errors.Is(err, planning_usecase.ErrPairingSharerForbidden) {
			return writeAPIError(c, http.StatusForbidden, MsgForbidden)
		}
		if resp := apiUUIDResolveError(c, err); resp != nil {
			return resp
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]any{"sharers": sharers})
}

func (h *Handler) UpdatePairingSharers(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	var req struct {
		SharerUserUuids []string `json:"sharerUserUuids"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	sharers, err := h.deps.Planning.ReplacePairingSharersByUUID(
		claims.UserID,
		claims.Authority,
		claims.SystemRole,
		c.Param("uuid"),
		req.SharerUserUuids,
	)
	if err != nil {
		if errors.Is(err, planning_usecase.ErrPairingSharerForbidden) {
			return writeAPIError(c, http.StatusForbidden, MsgForbidden)
		}
		if errors.Is(err, planning_usecase.ErrPairingSharerInvalid) {
			return writeAPIError(c, http.StatusBadRequest, MsgInvalidSharerUUID)
		}
		if resp := apiUUIDResolveError(c, err); resp != nil {
			return resp
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]any{"sharers": sharers})
}

func (h *Handler) DeletePairing(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	if err := h.deps.Planning.BreakPairingByUUID(
		claims.UserID,
		claims.Authority,
		claims.SystemRole,
		c.Param("uuid"),
		h.deps.Management.PairingDeleter,
	); err != nil {
		if errors.Is(err, planning_usecase.ErrBreakPairingForbidden) {
			return writeAPIError(c, http.StatusForbidden, MsgForbidden)
		}
		if resp := apiUUIDResolveError(c, err); resp != nil {
			return resp
		}
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) CreatePairingsBulk(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	file, err := c.FormFile("file")
	if err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidFile)
	}
	src, err := file.Open()
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	defer src.Close()
	data, err := io.ReadAll(src)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	format := c.FormValue("format")
	scope, err := h.deps.Planning.PairCreationScopeUserUUIDs(
		claims.UserID,
		claims.Authority,
		authctx.SystemRole(c),
	)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	err = h.deps.Management.PairingCreator.CreatePairingsFromFile(data, format, scope, claims.UserID)
	return writePairingBulkResult(c, err)
}

func writePairingBulkResult(c *echo.Context, err error) error {
	if err == nil {
		return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
	}
	var formatErr *pairing_mng_usecase.PairingBulkFormatError
	if errors.As(err, &formatErr) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": formatErr.Message})
	}
	var bulkErr *pairing_mng_usecase.PairingBulkError
	if errors.As(err, &bulkErr) {
		return c.JSON(http.StatusBadRequest, map[string]any{"errors": bulkErr.Rows})
	}
	return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
}

func validatePairingInput(req *inputmodel.PairingInput) error {
	if req.MentorUuid == "" {
		return errors.New(MsgMentorRequired)
	}
	if len(req.Targets) == 0 {
		return errors.New(MsgTargetsRequired)
	}
	for i := range req.Targets {
		if req.Targets[i].TargetUuid == "" {
			return errors.New(MsgTargetUUIDRequired)
		}
	}
	return nil
}
