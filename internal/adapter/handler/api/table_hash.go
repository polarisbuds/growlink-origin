package api

import (
	"growlink/internal/domain/valueobject"

	"github.com/labstack/echo/v5"
)

const tableHashHeader = "X-Table-Hash"

func (h *Handler) writeJSONWithTableHash(c *echo.Context, status int, payload any, keys ...valueobject.TableTokenKey) error {
	h.attachTableHash(c, keys...)
	return c.JSON(status, payload)
}

func (h *Handler) loadStableMaster(c *echo.Context, keys []valueobject.TableTokenKey, load func() (any, error)) (any, error) {
	if h.deps.TableCache != nil && len(keys) > 0 {
		_ = h.deps.TableCache.Ensure(keys...)
	}
	var payload any
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		before := h.currentTableHash(c, keys)
		payload, err = load()
		if err != nil {
			return nil, err
		}
		after := h.currentTableHash(c, keys)
		if after == "" || before == after {
			if after != "" {
				c.Response().Header().Set(tableHashHeader, after)
			}
			return payload, nil
		}
	}
	return payload, nil
}

func (h *Handler) currentTableHash(c *echo.Context, keys []valueobject.TableTokenKey) string {
	if h.deps.TableCache == nil || len(keys) == 0 {
		return ""
	}
	_, current, err := h.deps.TableCache.CheckHash(c.Request().Context(), c.QueryParam("hash"), keys...)
	if err != nil {
		return ""
	}
	return current
}

func (h *Handler) attachTableHash(c *echo.Context, keys ...valueobject.TableTokenKey) {
	if current := h.currentTableHash(c, keys); current != "" {
		c.Response().Header().Set(tableHashHeader, current)
		return
	}
	if h.deps.TableCache == nil || len(keys) == 0 {
		return
	}
	if err := h.deps.TableCache.Ensure(keys...); err != nil {
		return
	}
	if current := h.currentTableHash(c, keys); current != "" {
		c.Response().Header().Set(tableHashHeader, current)
	}
}

func masterUserKeys() []valueobject.TableTokenKey {
	return []valueobject.TableTokenKey{
		valueobject.UsersToken,
		valueobject.DepartmentsToken,
		valueobject.DepartmentMembersToken,
		valueobject.TeamsToken,
		valueobject.TeamMembersToken,
		valueobject.RolesToken,
	}
}

func masterOrgKeys() []valueobject.TableTokenKey {
	return []valueobject.TableTokenKey{
		valueobject.DepartmentsToken,
		valueobject.DepartmentHierarchiesToken,
		valueobject.DepartmentMembersToken,
		valueobject.TeamsToken,
		valueobject.TeamMembersToken,
		valueobject.UsersToken,
		valueobject.RolesToken,
	}
}

func masterDirectoryKeys() []valueobject.TableTokenKey {
	return []valueobject.TableTokenKey{
		valueobject.UsersToken,
		valueobject.DepartmentsToken,
		valueobject.DepartmentMembersToken,
		valueobject.TeamsToken,
		valueobject.TeamMembersToken,
		valueobject.RolesToken,
	}
}
