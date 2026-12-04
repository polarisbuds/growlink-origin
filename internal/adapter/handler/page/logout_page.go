package page

import (
	"net/http"

	"growlink/internal/adapter/handler/authctx"
	"growlink/internal/shared/config"

	"github.com/labstack/echo/v5"
)

func (h *Handler) LogoutPage(c *echo.Context) error {
	c.SetCookie(&http.Cookie{Name: authctx.CookieNameToken, Value: "", Path: config.CookiePath(), MaxAge: -1})
	return c.Render(http.StatusOK, "logout.html", map[string]any{"BasePath": config.GetBasePath()})
}
