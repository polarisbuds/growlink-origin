package handler

import (
	"growlink/internal/adapter/handler/authctx"
	"html/template"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func NewEcho(accessLogger, panicLogger *slog.Logger) *echo.Echo {
	ec := echo.New()

	tmpl := template.New("")
	tmpl.Funcs(template.FuncMap{
		"dict":   MakeMapFunc,
		"themes": ThemeOptions,
	})

	err := filepath.Walk("pages", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".html") {
			if _, err := tmpl.ParseFiles(path); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		slog.Error("failed to load templates", "err", err)
	}

	ec.Renderer = &echo.TemplateRenderer{Template: tmpl}

	if accessLogger != nil {
		ec.Logger = accessLogger
	}

	var rateLimitSkipPaths = map[string]struct{}{
		"/api/v1/avatar/me":          {},
		"/api/v1/management/options": {},
		"/api/v1/avatar/icons":       {},
	}
	var bodyLimitSkipPaths = map[string]struct{}{
		"/api/v1/setting/icon":             {},
		"/api/v1/management/pairings/bulk": {},
	}

	recoverMW := newRecoverMiddleware(panicLogger)
	middleWares := []echo.MiddlewareFunc{
		RequestID(),
		recoverMW.middleware,
		middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
			Store: middleware.NewRateLimiterMemoryStore(10),
			Skipper: func(c *echo.Context) bool {
				path := c.Path()
				if strings.HasPrefix(path, "/_app") {
					return true
				}
				if _, ok := rateLimitSkipPaths[path]; ok {
					return true
				}
				return false
			},
			IdentifierExtractor: func(c *echo.Context) (string, error) {
				if claims := authctx.Claims(c); claims != nil {
					return "user:" + claims.UUID, nil
				}
				return "ip:" + c.RealIP(), nil
			},
		}),
		middleware.BodyLimitWithConfig(middleware.BodyLimitConfig{
			Skipper: func(c *echo.Context) bool {
				if _, ok := bodyLimitSkipPaths[c.Path()]; ok {
					return true
				}
				return false
			},
			LimitBytes: 5 * 1024 * 1024, // 5MB
		}),
		middleware.ContextTimeout(10 * time.Second),
		middleware.RequestLogger(),
	}

	ec.Use(middleWares...)
	return ec
}

type recoverMiddleware struct {
	panicLogger *slog.Logger
}

func newRecoverMiddleware(panicLogger *slog.Logger) *recoverMiddleware {
	return &recoverMiddleware{panicLogger: panicLogger}
}

func (rm *recoverMiddleware) middleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		defer func() {
			if r := recover(); r != nil {
				stack := debug.Stack()
				rm.panicLogger.Error(
					"Unhandled panic occurred",
					slog.Any("panic", r),
					slog.String("stacktrace", string(stack)),
				)
			}
		}()
		return next(c)
	}
}
