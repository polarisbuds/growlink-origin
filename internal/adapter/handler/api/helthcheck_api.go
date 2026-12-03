package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func (handler *Handler) Helthcheck(c *echo.Context) error {
	if err := handler.deps.HealthCheck.Check(c.Request().Context()); err != nil {
		return c.NoContent(http.StatusServiceUnavailable)
	}
	return c.NoContent(http.StatusOK)
}
