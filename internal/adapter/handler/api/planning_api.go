package api

import (
	"net/http"

	"growlink/internal/adapter/handler/authctx"
	planning_usecase "growlink/internal/application/usecase/planning_usecase"
	"growlink/internal/shared/auth"

	"github.com/labstack/echo/v5"
)

func (h *Handler) ListPlanningDirectory(c *echo.Context) error {
	claims := authctx.Claims(c)
	viewerID := uint(0)
	includeManaged := false
	if claims != nil {
		viewerID = claims.UserID
		includeManaged = h.deps.Planning != nil
	}
	payload, err := h.loadStableMaster(c, masterDirectoryKeys(), func() (any, error) {
		return h.loadPlanningDirectory(c, claims, viewerID, includeManaged)
	})
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, payload)
}

func (h *Handler) loadPlanningDirectory(c *echo.Context, claims *auth.CustomClaims, viewerID uint, includeManaged bool) (*planning_usecase.PlanningDirectoryResponse, error) {
	out, err := h.deps.Planning.ListDirectory(viewerID, includeManaged)
	if err != nil {
		return nil, err
	}
	if err = h.applyDirectoryPairCreation(c, claims, out); err != nil {
		return nil, err
	}
	if c.QueryParam("orgPick") == "1" && claims != nil {
		if err = h.deps.Planning.ApplyOrgPickToDirectory(out, viewerID, authctx.SystemRole(c)); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (h *Handler) applyDirectoryPairCreation(c *echo.Context, claims *auth.CustomClaims, out *planning_usecase.PlanningDirectoryResponse) error {
	if c.QueryParam("pairCreation") != "1" || claims == nil {
		return nil
	}
	scope, err := h.deps.Planning.PairCreationScopeUserUUIDs(
		claims.UserID,
		claims.Authority,
		authctx.SystemRole(c),
	)
	if err != nil {
		return err
	}
	if scope == nil {
		return nil
	}
	filtered := make([]planning_usecase.PlanningDirectoryUser, 0, len(out.Users))
	for _, u := range out.Users {
		if scope[u.UUID] {
			filtered = append(filtered, u)
		}
	}
	out.Users = filtered
	return nil
}
