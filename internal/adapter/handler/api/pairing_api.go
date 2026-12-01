package api

import (
	"errors"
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
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	systemRole := authctx.SystemRole(c)
	page, hasPage, err := parsePairingsListPage(c)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	filter, err := parsePlanningPairingsListFilter(c)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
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
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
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
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, list)
	}
	list, err := h.deps.Planning.ListPairingsForManagement(claims.UserID, claims.Authority, systemRole)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, list)
}

func (h *Handler) ListPairingsForMeeting(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	list, err := h.deps.Planning.ListPairingsForMeeting(claims.UserID, claims.Authority, authctx.SystemRole(c))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, list)
}

func (h *Handler) GetPairing(c *echo.Context) error {
	pairUUID, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid uuid"})
	}
	pair, err := h.deps.Management.Pairing.GetPairingByUUID(pairUUID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}
	return c.JSON(http.StatusOK, pair)
}

func (h *Handler) CreatePairing(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req inputmodel.PairingInput
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := validatePairingInput(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	scope, err := h.deps.Planning.PairCreationScopeUserUUIDs(claims.UserID, claims.Authority, authctx.SystemRole(c))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if scope != nil {
		if len(scope) == 0 {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		if !scope[req.MentorUuid] {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		for _, target := range req.Targets {
			if !scope[target.TargetUuid] {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
			}
		}
	}
	if err := h.deps.Management.PairingCreator.CreatePairingFromInput(req, claims.UserID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) ListPairingSharers(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	sharers, err := h.deps.Planning.ListPairingSharersByUUID(
		claims.UserID,
		claims.Authority,
		claims.SystemRole,
		c.Param("uuid"),
	)
	if err != nil {
		if errors.Is(err, planning_usecase.ErrPairingSharerForbidden) {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		if resp := apiUUIDResolveError(c, err); resp != nil {
			return resp
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"sharers": sharers})
}

func (h *Handler) UpdatePairingSharers(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req struct {
		SharerUserUuids []string `json:"sharerUserUuids"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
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
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		if errors.Is(err, planning_usecase.ErrPairingSharerInvalid) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid sharer uuid"})
		}
		if resp := apiUUIDResolveError(c, err); resp != nil {
			return resp
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"sharers": sharers})
}

func (h *Handler) DeletePairing(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	if err := h.deps.Planning.BreakPairingByUUID(
		claims.UserID,
		claims.Authority,
		claims.SystemRole,
		c.Param("uuid"),
		h.deps.Management.PairingDeleter,
	); err != nil {
		if errors.Is(err, planning_usecase.ErrBreakPairingForbidden) {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		if resp := apiUUIDResolveError(c, err); resp != nil {
			return resp
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) CreatePairingsBulk(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req inputmodel.PairingBulkInput
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if len(req.Groups) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "groups are required"})
	}
	if err := h.pairingBulkScopeError(c, req.Groups); err != nil {
		if errors.Is(err, errPairingBulkForbidden) {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	err := h.deps.Management.PairingCreator.CreatePairingsFromBulk(req, claims.UserID)
	return writePairingBulkResult(c, err)
}

var errPairingBulkForbidden = errors.New("forbidden")

func (h *Handler) pairingBulkScopeError(c *echo.Context, groups []inputmodel.PairingBulkGroupInput) error {
	claims := authctx.Claims(c)
	scope, err := h.deps.Planning.PairCreationScopeUserUUIDs(claims.UserID, claims.Authority, authctx.SystemRole(c))
	if err != nil {
		return err
	}
	if scope == nil || bulkGroupsInScope(scope, groups) {
		return nil
	}
	return errPairingBulkForbidden
}

func bulkGroupsInScope(scope map[string]bool, groups []inputmodel.PairingBulkGroupInput) bool {
	if len(scope) == 0 {
		return false
	}
	for i := range groups {
		if !scope[groups[i].Mentor.Uuid] {
			return false
		}
		for j := range groups[i].Mentees {
			if !scope[groups[i].Mentees[j].Uuid] {
				return false
			}
		}
	}
	return true
}

func writePairingBulkResult(c *echo.Context, err error) error {
	if err == nil {
		return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
	}
	var bulkErr *pairing_mng_usecase.PairingBulkError
	if errors.As(err, &bulkErr) {
		return c.JSON(http.StatusBadRequest, map[string]any{"errors": bulkErr.Rows})
	}
	return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func validatePairingInput(req *inputmodel.PairingInput) error {
	if req.MentorUuid == "" {
		return errors.New("mentorUuid is required")
	}
	if len(req.Targets) == 0 {
		return errors.New("targets are required")
	}
	for i := range req.Targets {
		if req.Targets[i].TargetUuid == "" {
			return errors.New("targetUuid is required")
		}
	}
	return nil
}
