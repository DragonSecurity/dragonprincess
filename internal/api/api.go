// Package api wires the HTTP surface: the Huma (OpenAPI 3.1) content API, the
// media and health endpoints, and the frontend. The OpenAPI document Huma
// builds here is the source the TypeScript SDK is generated from.
package api

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/DragonSecurity/dragonprincess/internal/auth"
	"github.com/DragonSecurity/dragonprincess/internal/buildinfo"
	"github.com/DragonSecurity/dragonprincess/internal/config"
	"github.com/DragonSecurity/dragonprincess/internal/store"
	"github.com/DragonSecurity/dragonprincess/internal/theme"
	"github.com/DragonSecurity/dragonprincess/internal/web"
)

// SessionCookie holds the admin session token. Host-only (no Domain),
// HttpOnly, SameSite=Strict, Secure whenever the site is on HTTPS.
const SessionCookie = "dp_session"

// securityScheme is the OpenAPI name for cookie auth on admin operations.
const securityScheme = "session"

type Deps struct {
	Store *store.Store
	Auth  *auth.Service
	Theme *theme.Theme // nil: React renders every page
}

type server struct {
	cfg  config.Config
	st   *store.Store
	auth *auth.Service
}

// New builds the router. With nil deps it still registers every operation,
// which is all `generate spec` needs.
func New(cfg config.Config, deps Deps) (http.Handler, huma.API) {
	s := &server{cfg: cfg, st: deps.Store, auth: deps.Auth}

	r := chi.NewRouter()
	r.Use(middleware.Recoverer, requestLog, securityHeaders(cfg))

	hc := huma.DefaultConfig("dragonprincess.info", buildinfo.Version)
	hc.Info.Description = "Headless CMS behind dragonprincess.info. Public operations serve " +
		"published content; `admin-*` operations require the owner's passkey session."
	hc.OpenAPIPath = "/api/openapi"
	hc.DocsPath = "/api/docs"
	hc.DocsRenderer = huma.DocsRendererScalar
	hc.SchemasPath = "/api/schemas"
	hc.CreateHooks = nil // no $schema links in bodies: keeps generated SDK types clean
	hc.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		securityScheme: {Type: "apiKey", In: "cookie", Name: SessionCookie},
	}
	api := humachi.New(r, hc)
	api.UseMiddleware(s.requireSession(api))

	s.registerPublic(api)
	s.registerAuth(api)
	s.registerAdmin(api)

	r.Get("/media/{id}", s.serveMedia)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		if s.st == nil || s.st.Ping(req.Context()) != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	if s.st != nil {
		web.Mount(r, cfg, s.st, deps.Theme)
	}
	return r, api
}

// requireSession enforces the "session" security requirement declared on
// admin operations. Declaring it on the operation is what both protects the
// route and documents it in the spec, so the two cannot drift.
func (s *server) requireSession(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		needs := false
		for _, req := range ctx.Operation().Security {
			if _, ok := req[securityScheme]; ok {
				needs = true
			}
		}
		if !needs {
			next(ctx)
			return
		}
		c, err := huma.ReadCookie(ctx, SessionCookie)
		if err != nil || s.auth == nil || !s.auth.Authenticate(ctx.Context(), c.Value) {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "sign in required")
			return
		}
		next(ctx)
	}
}

var adminSecurity = []map[string][]string{{securityScheme: {}}}

// mapErr turns domain errors into HTTP problems.
func mapErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, store.ErrNotFound):
		return huma.Error404NotFound("not found")
	case errors.Is(err, store.ErrConflict):
		return huma.Error409Conflict("slug is already in use")
	case errors.Is(err, store.ErrBadReference), errors.Is(err, store.ErrPinNeedsCornerstone),
		errors.Is(err, store.ErrNotImage):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, store.ErrLastCredential):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, auth.ErrForbidden):
		return huma.Error403Forbidden("enrollment token is invalid, expired or used")
	case errors.Is(err, auth.ErrCeremony):
		slog.Info("passkey ceremony rejected", "err", err)
		return huma.Error400BadRequest("passkey verification failed")
	}
	slog.Error("request failed", "err", err)
	return huma.Error500InternalServerError("internal error")
}

func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.Info("http", "method", r.Method, "path", r.URL.Path, "status", ww.Status(),
			"bytes", ww.BytesWritten(), "dur", time.Since(start).Round(time.Microsecond))
	})
}
