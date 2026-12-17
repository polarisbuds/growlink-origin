package api

import (
	"net/http"

	"growlink/internal/adapter/handler/authctx"
	"growlink/internal/application/usecase/authenticate_usecase"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Login(c *echo.Context) error {
	const op = "api.Login"
	ctx := requestCtx(c)
	var req struct {
		Method   string `json:"method"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.Bind(&req); err != nil {
		logHandlerWarn(ctx, op, "リクエスト不正", http.StatusBadRequest, handlerAttrs(c)...)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	var (
		loginResult authenticate_usecase.LoginResult
		err         error
	)
	switch req.Method {
	case "ldap":
		loginResult, err = h.deps.Auth.LoginLDAP(ctx, req.Email, req.Password)
	case "basic":
		loginResult, err = h.deps.Auth.LoginBasic(ctx, req.Email, req.Password)
	default:
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid method"})
	}
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	authctx.SetTokenCookie(c, loginResult.Token)
	return c.JSON(http.StatusOK, loginResult.User)
}

func (h *Handler) Logout(c *echo.Context) error {
	claims := authctx.Claims(c)
	h.deps.UserSession.Logout(c.Request().Context(), claims.UUID)
	authctx.ClearTokenCookie(c)
	return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
}
