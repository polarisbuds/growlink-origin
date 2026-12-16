package api

import (
	"net/http"

	"growlink/internal/adapter/handler/authctx"
	"growlink/internal/application/usecase/setting_usecase"

	"github.com/labstack/echo/v5"
)

func (h *Handler) UploadIcon(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	file, err := c.FormFile("icon")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid file"})
	}
	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer src.Close()
	if err := h.deps.Setting.RegistIcon(claims.UserID, file.Filename, src); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) DeleteIcon(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	if err := h.deps.SettingRm.RemoveIconByUserID(claims.UserID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) UpdateSetting(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	var req struct {
		LineWorksID                     string `json:"lineWorksId"`
		NotifyRemindEnabled             *bool  `json:"notifyRemindEnabled"`
		NotifySubmitEnabled             *bool  `json:"notifySubmitEnabled"`
		NotifyCancelSubmittedEnabled    *bool  `json:"notifyCancelSubmittedEnabled"`
		NotifyCreateMeetingEnabled      *bool  `json:"notifyCreateMeetingEnabled"`
		NotifySetImplementDateEnabled   *bool  `json:"notifySetImplementDateEnabled"`
		NotifyClearImplementDateEnabled *bool  `json:"notifyClearImplementDateEnabled"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	in := setting_usecase.ProfileUpdateInput{
		LineWorksID:                     req.LineWorksID,
		NotifyRemindEnabled:             req.NotifyRemindEnabled,
		NotifySubmitEnabled:             req.NotifySubmitEnabled,
		NotifyCancelSubmittedEnabled:    req.NotifyCancelSubmittedEnabled,
		NotifyCreateMeetingEnabled:      req.NotifyCreateMeetingEnabled,
		NotifySetImplementDateEnabled:   req.NotifySetImplementDateEnabled,
		NotifyClearImplementDateEnabled: req.NotifyClearImplementDateEnabled,
	}
	if err := h.deps.Profile.UpdateProfile(claims.UserID, in); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func (h *Handler) GetProfile(c *echo.Context) error {
	claims := authctx.Claims(c)
	if claims == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	profile, err := h.deps.Profile.GetProfile(claims.UserID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, profile)
}
