package api

import (
	"net/http"
	"strings"

	"github.com/qrave1/Inboxer/internal/application/config"
)

// CORS middleware for handling CORS requests.
func CORS(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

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
					w.Header().Set("Access-Control-Allow-Origin", origin)
				} else if cfg.HTTP.CORSDevMode {
					w.Header().Set("Access-Control-Allow-Origin", "*")
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-CSRF-Token")
				w.Header().Set("Access-Control-Expose-Headers", "Link")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Max-Age", "300")
			}

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
