package page

import (
	"net/http"

	"growlink/internal/shared/config"

	"github.com/labstack/echo/v5"
)

func (h *Handler) LogoutPage(c *echo.Context) error {
	return c.Render(http.StatusOK, "logout.html", map[string]any{"BasePath": config.GetBasePath()})
}
