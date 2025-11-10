package http

import (
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/qrave1/Inboxer/internal/application/config"
)

// CORSMiddleware создает middleware для обработки CORS запросов.
func CORSMiddleware(cfg *config.Config) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			origin := c.Request().Header.Get("Origin")

			var allowedOrigins []string
			if cfg.HTTP.CORSDevMode {
				allowedOrigins = []string{"*"}
			} else {
				if cfg.HTTP.CORSAllowed == "*" {
					allowedOrigins = []string{"*"}
				} else {
					allowedOrigins = strings.Split(cfg.HTTP.CORSAllowed, ",")
					for i := range allowedOrigins {
						allowedOrigins[i] = strings.TrimSpace(allowedOrigins[i])
					}
				}
			}

			allowed := false
			if len(allowedOrigins) > 0 && allowedOrigins[0] == "*" {
				allowed = true
			} else {
				for _, allowedOrigin := range allowedOrigins {
					if origin == allowedOrigin {
						allowed = true
						break
					}
				}
			}

			if allowed {
				if origin != "" {
					c.Response().Header().Set("Access-Control-Allow-Origin", origin)
				} else if cfg.HTTP.CORSDevMode {
					c.Response().Header().Set("Access-Control-Allow-Origin", "*")
				}
				c.Response().Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
				c.Response().Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-CSRF-Token, X-User-ID")
				c.Response().Header().Set("Access-Control-Expose-Headers", "Link")
				c.Response().Header().Set("Access-Control-Allow-Credentials", "true")
				c.Response().Header().Set("Access-Control-Max-Age", "300")
			}

			if c.Request().Method == "OPTIONS" {
				return c.NoContent(204)
			}

			return next(c)
		}
	}
}
