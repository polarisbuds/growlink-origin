package api

import (
	"errors"
	"net/http"

	"growlink/internal/adapter/handler/authctx"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func (h *Handler) AvatarMe(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	user, err := h.deps.Profile.GetByIDForSession(claims.UserID)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	canAccessPairs, err := h.deps.Planning.HasPairManagementAccess(claims.UserID, claims.Authority, claims.SystemRole)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	canSpecifyPair, err := h.deps.Planning.CanSpecifyPairMeeting(claims.UserID, claims.SystemRole, claims.Authority)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]any{
		"uuid":           claims.UUID,
		"name":           claims.Name,
		"email":          claims.Email,
		"imageUri":       user.ImageURI,
		"isSystemAdmin":  authctx.IsSystemAdmin(c),
		"isAnalyst":      authctx.IsAnalyst(c),
		"canPairing":     authctx.CanPairing(c),
		"canAccessPairs": canAccessPairs,
		"canSpecifyPair": canSpecifyPair,
	})
}

func (h *Handler) AvatarInfo(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return writeAPIError(c, http.StatusUnauthorized, MsgUnauthorized)
	}
	user, err := h.deps.Profile.GetUserWithAvatarByID(claims.UserID)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusInternalServerError, err, "処理に失敗しました")
	}
	return c.JSON(http.StatusOK, map[string]any{
		"name":        claims.Name,
		"email":       claims.Email,
		"imageBase64": user.ImageBase64,
	})
}

func (h *Handler) AvatarByUUID(c *echo.Context) error {
	user, err := h.deps.Profile.GetUserWithAvatarByUUID(c.Param("uuid"))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return writeAPIError(c, http.StatusNotFound, MsgUserNotFound)
		}
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	return c.JSON(http.StatusOK, map[string]any{
		"uuid":        user.UUID.String(),
		"name":        user.Name,
		"email":       user.Email,
		"imageBase64": user.ImageBase64,
	})
}

func (h *Handler) AvatarIcon(c *echo.Context) error {
	out, err := h.deps.Profile.GetAvatarIconByUUID(c.Param("uuid"))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return writeAPIError(c, http.StatusNotFound, MsgUserNotFound)
		}
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidUUID)
	}
	return c.JSON(http.StatusOK, out)
}

func (h *Handler) AvatarIcons(c *echo.Context) error {
	var req struct {
		UUIDs []string `json:"uuids"`
	}
	if err := c.Bind(&req); err != nil {
		return writeAPIError(c, http.StatusBadRequest, MsgInvalidInput)
	}
	icons, err := h.deps.Profile.GetAvatarIconsByUUIDs(req.UUIDs)
	if err != nil {
		return writeAPIErrorFromErr(c, http.StatusBadRequest, err, MsgInvalidInput)
	}
	return c.JSON(http.StatusOK, map[string]any{"icons": icons})
}
