package api

import (
	"net/http"

	"growlink/internal/adapter/handler/authctx"
	planning_usecase "growlink/internal/application/usecase/planning_usecase"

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
	out, err := h.deps.Planning.ListDirectory(viewerID, includeManaged)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if c.QueryParam("pairCreation") == "1" && claims != nil {
		scope, scopeErr := h.deps.Planning.PairCreationScopeUserUUIDs(
			claims.UserID,
			claims.Authority,
			authctx.SystemRole(c),
		)
		if scopeErr != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": scopeErr.Error()})
		}
		if scope != nil {
			filtered := make([]planning_usecase.PlanningDirectoryUser, 0, len(out.Users))
			for _, u := range out.Users {
				if scope[u.UUID] {
					filtered = append(filtered, u)
				}
			}
			out.Users = filtered
		}
	}
	if c.QueryParam("orgPick") == "1" && claims != nil {
		if err := h.deps.Planning.ApplyOrgPickToDirectory(out, viewerID, authctx.SystemRole(c)); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	}
	return c.JSON(http.StatusOK, out)
}
