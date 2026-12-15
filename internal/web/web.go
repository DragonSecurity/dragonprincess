// Package web serves the public site and the React UI. With a theme, the public
// pages are rendered in Go (site.go) and React serves only the admin; without
// one, React serves everything. In embed mode the built SPA ships inside the
// binary, and every HTML response gets route-specific <head> tags (title,
// description, Open Graph, JSON-LD) taken from the CMS, so crawlers and link
// unfurlers see real content without server-side React.
package web

import (
	"bytes"
	"embed"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/DragonSecurity/dragonprincess/internal/config"
	"github.com/DragonSecurity/dragonprincess/internal/store"
	"github.com/DragonSecurity/dragonprincess/internal/theme"
)

//go:embed all:webdist
var webdist embed.FS

// Markers in ui/index.html. Everything between them is replaced per request.
const (
	headStart = "<!--dp:head-->"
	headEnd   = "<!--/dp:head-->"
)

// CSP allows only same-origin script. Inline styles stay allowed for the
// React UI's style props; images may come from https for embedded markdown.
const CSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: https:; font-src 'self'; connect-src 'self'; object-src 'none'; " +
	"base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// Mount attaches the SEO documents and the frontend to the router. A nil
// theme leaves every page to React.
func Mount(r chi.Router, cfg config.Config, st *store.Store, th *theme.Theme) {
	seo := &seo{cfg: cfg, st: st}
	r.Get("/robots.txt", seo.robots)
	r.Get("/sitemap.xml", seo.sitemap)
	r.Get("/rss.xml", seo.rss)

	themed := func(next http.Handler) http.HandlerFunc {
		if th == nil {
			return next.ServeHTTP
		}
		return (&site{th: th, seo: seo, next: next}).ServeHTTP
	}

	switch cfg.Frontend {
	case "proxy":
		target, _ := url.Parse(cfg.ViteURL)
		proxy := httputil.NewSingleHostReverseProxy(target)
		r.NotFound(themed(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if strings.HasPrefix(req.URL.Path, "/api/") {
				http.NotFound(w, req)
				return
			}
			proxy.ServeHTTP(w, req) // websocket upgrades (HMR) pass through
		})))
	case "embed":
		dist, _ := fs.Sub(webdist, "webdist")
		r.NotFound(themed(spa(dist, seo)))
	}
}

func spa(dist fs.FS, seo *seo) http.Handler {
	index, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		slog.Warn("UI is not built; serving a placeholder. Run `just ui`.")
		index = []byte(`<!doctype html><html><head>` + headStart + headEnd +
			`</head><body><p>UI not built. Run <code>just ui</code>.</p></body></html>`)
	}
	before, after, ok := splitHead(index)
	if !ok {
		slog.Warn("ui/index.html has no dp:head markers; meta injection disabled")
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p := path.Clean(r.URL.Path)
		if p == "/index.html" {
			p = "/"
		}
		if strings.HasPrefix(p, "/api/") {
			http.NotFound(w, r)
			return
		}
		if p != "/" && serveFile(w, r, dist, strings.TrimPrefix(p, "/")) {
			return
		}
		// A request for a missing asset is a 404, not the app shell.
		if path.Ext(p) != "" {
			http.NotFound(w, r)
			return
		}

		meta := seo.resolve(r.Context(), p)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		if !ok {
			w.WriteHeader(meta.Status)
			_, _ = w.Write(index)
			return
		}
		var buf bytes.Buffer
		buf.Write(before)
		if err := headTmpl.Execute(&buf, meta); err != nil {
			slog.Error("render head", "err", err)
		}
		buf.Write(after)
		w.WriteHeader(meta.Status)
		_, _ = w.Write(buf.Bytes())
	})
}

func splitHead(index []byte) (before, after []byte, ok bool) {
	i := bytes.Index(index, []byte(headStart))
	j := bytes.Index(index, []byte(headEnd))
	if i < 0 || j < i {
		return nil, nil, false
	}
	return index[:i], index[j+len(headEnd):], true
}

func serveFile(w http.ResponseWriter, r *http.Request, dist fs.FS, name string) bool {
	data, err := fs.ReadFile(dist, name)
	if err != nil {
		return false
	}
	if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	if strings.HasPrefix(name, "assets/") { // content-hashed by Vite
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	if r.Method == http.MethodHead {
		return true
	}
	_, _ = w.Write(data)
	return true
}
