package authctx

import (
	"growlink/internal/shared/auth"
	"growlink/internal/shared/config"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
)

const CookieNameToken = "access_token"

func Claims(c *echo.Context) *auth.CustomClaims {
	token, ok := c.Get("user").(*jwt.Token)
	if !ok || token == nil {
		return nil
	}
	custom, ok := token.Claims.(*auth.CustomClaims)
	if !ok {
		return nil
	}
	return custom
}

func SetTokenCookie(c *echo.Context, token string) {
	c.SetCookie(&http.Cookie{
		Name:     CookieNameToken,
		Value:    token,
		Path:     config.CookiePath(),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
}

func ClearTokenCookie(c *echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:   CookieNameToken,
		Value:  "",
		Path:   config.CookiePath(),
		MaxAge: -1,
	})
}
