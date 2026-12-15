package api

import (
	"net/http"
	"strings"

	"github.com/DragonSecurity/dragonprincess/internal/config"
	"github.com/DragonSecurity/dragonprincess/internal/web"
)

func securityHeaders(cfg config.Config) func(http.Handler) http.Handler {
	origin := cfg.Origin()
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Cross-Origin-Opener-Policy", "same-origin")
			h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), "+
				"publickey-credentials-get=(self), publickey-credentials-create=(self)")
			// Vite's dev server injects inline scripts and a websocket; only the
			// built UI runs under the strict policy. Huma's docs page sets its own.
			if cfg.Frontend != "proxy" {
				h.Set("Content-Security-Policy", web.CSP)
			}
			if cfg.Secure() {
				h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
			}

			// CSRF: a state-changing API request must come from our own origin.
			// SameSite=Strict already keeps the cookie off cross-site requests;
			// this also covers login CSRF, where no cookie is involved yet.
			if strings.HasPrefix(r.URL.Path, "/api/") && !safeMethod(r.Method) &&
				r.Header.Get("Origin") != origin {
				http.Error(w, "cross-origin request refused", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}
