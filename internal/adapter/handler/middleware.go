package handler

import (
	"log/slog"
	"net/http"

	"growlink/internal/adapter/handler/authctx"
	"growlink/internal/application/usecase/planning_usecase"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	"growlink/internal/shared/auth"
	"growlink/internal/shared/config"
	logutils "growlink/internal/shared/logUtils"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v5"
	"github.com/labstack/echo/v5"
)

func JWTConfig(auditLogger *slog.Logger) echo.MiddlewareFunc {
	return echojwt.WithConfig(echojwt.Config{
		NewClaimsFunc: func(c *echo.Context) jwt.Claims { return new(auth.CustomClaims) },
		SigningKey:    []byte(config.GetJWTKey()),
		TokenLookup:   "cookie:" + authctx.CookieNameToken,
		ErrorHandler: func(c *echo.Context, err error) error {
			auditLogger.Error("jwt-page-error", slog.String("error", err.Error()))
			return c.Redirect(http.StatusFound, config.PublicPath("/login"))
		},
	})
}

func APIJWTConfig(auditLogger *slog.Logger) echo.MiddlewareFunc {
	return echojwt.WithConfig(echojwt.Config{
		NewClaimsFunc: func(c *echo.Context) jwt.Claims { return new(auth.CustomClaims) },
		SigningKey:    []byte(config.GetJWTKey()),
		TokenLookup:   "cookie:" + authctx.CookieNameToken,
		ErrorHandler: func(c *echo.Context, err error) error {
			auditLogger.Error("jwt-api-error", slog.String("error", err.Error()))
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		},
	})
}

func AuthorityAtLeast(min valueobject.Authority) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			claims := authctx.Claims(c)
			if claims == nil || int(claims.Authority) < int(min) {
				return c.Redirect(http.StatusFound, config.PublicPath("/"))
			}
			return next(c)
		}
	}
}

func SystemAdminPage() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if !authctx.IsSystemAdmin(c) {
				return c.Redirect(http.StatusFound, config.PublicPath("/"))
			}
			return next(c)
		}
	}
}

func SystemAdminAPI() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if !authctx.IsSystemAdmin(c) {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
			}
			return next(c)
		}
	}
}

func ProgressPage() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if !authctx.CanViewProgress(c) && !authctx.IsSystemAdmin(c) && !authctx.IsAnalyst(c) {
				return c.Redirect(http.StatusFound, config.PublicPath("/"))
			}
			return next(c)
		}
	}
}

func ProgressAPI() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if !authctx.CanViewProgress(c) && !authctx.IsSystemAdmin(c) && !authctx.IsAnalyst(c) {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
			}
			return next(c)
		}
	}
}

func PairingPlanningPage() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if !authctx.CanAccessPairingPlanning(c) {
				return c.Redirect(http.StatusFound, config.PublicPath("/"))
			}
			return next(c)
		}
	}
}

func PairingPlanningAPI() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if !authctx.CanAccessPairingPlanning(c) {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
			}
			return next(c)
		}
	}
}

func PlanningPairManagementPage(planning *planning_usecase.PlanningAccessUsecase) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			claims := authctx.Claims(c)
			if claims == nil {
				return c.Redirect(http.StatusFound, config.PublicPath("/login"))
			}
			ok, err := planning.HasPairManagementAccess(claims.UserID, claims.Authority, claims.SystemRole)
			if err != nil || !ok {
				return c.Redirect(http.StatusFound, config.PublicPath("/planning/meetings"))
			}
			return next(c)
		}
	}
}

func PlanningPairManagementAPI(planning *planning_usecase.PlanningAccessUsecase) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			claims := authctx.Claims(c)
			if claims == nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			}
			ok, err := planning.HasPairManagementAccess(claims.UserID, claims.Authority, claims.SystemRole)
			if err != nil {
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
			}
			if !ok {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
			}
			return next(c)
		}
	}
}

func redirectPage(to string) echo.HandlerFunc {
	return func(c *echo.Context) error {
		return c.Redirect(http.StatusFound, config.PublicPath(to))
	}
}

func AuthorityAtLeastAPI(min valueobject.Authority) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			claims := authctx.Claims(c)
			if claims == nil || int(claims.Authority) < int(min) {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
			}
			return next(c)
		}
	}
}

func ActiveUserCheck(userRepo repository_interface.UserRepository, auditLogger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			claims := authctx.Claims(c)
			if claims == nil {
				return next(c)
			}
			user, err := userRepo.GetByID(claims.UserID)
			if err != nil || user.Suspended {
				c.SetCookie(&http.Cookie{Name: authctx.CookieNameToken, Value: "", Path: config.CookiePath(), MaxAge: -1})
				return c.Redirect(http.StatusFound, config.PublicPath("/login"))
			}
			return next(c)
		}
	}
}

func ActiveUserCheckAPI(userRepo repository_interface.UserRepository, auditLogger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			claims := authctx.Claims(c)
			if claims == nil {
				return next(c)
			}
			user, err := userRepo.GetByID(claims.UserID)
			if err != nil || user.Suspended {
				c.SetCookie(&http.Cookie{Name: authctx.CookieNameToken, Value: "", Path: config.CookiePath(), MaxAge: -1})
				return c.JSON(http.StatusForbidden, map[string]string{"error": "account suspended"})
			}
			return next(c)
		}
	}
}

func auditLogging(auditLogger *slog.Logger, beforeAuth bool) echo.MiddlewareFunc {
	if auditLogger == nil {
		auditLogger = slog.Default()
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			req := c.Request()
			attrs := []any{
				slog.String("method", req.Method),
				slog.String("path", req.URL.Path),
				slog.String("remote_addr", req.RemoteAddr),
			}
			operatorUUID := ""
			if claims := authctx.Claims(c); claims != nil {
				operatorUUID = claims.UUID
			}
			if !beforeAuth {
				attrs = append(attrs, slog.Any("claims", authctx.Claims(c)))
			}
			attrs = append(attrs, logutils.RequestIdentityAttrs(
				operatorUUID,
				req.URL.Path,
				c.Param("uuid"),
				req.URL.Query().Get("departmentUuids"),
				req.URL.Query().Get("targetKind"),
			)...)
			auditLogger.Info("request", attrs...)
			return next(c)
		}
	}
}
