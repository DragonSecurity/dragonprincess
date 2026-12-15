// Package config reads runtime settings from DP_* environment variables.
package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	// Addr is the listen address.
	Addr string
	// BaseURL is the public origin, e.g. https://dragonprincess.info. It is the
	// WebAuthn relying party, the canonical URL host and the only Origin
	// allowed to make cookie-authenticated writes.
	BaseURL *url.URL
	// DataDir holds dragonprincess.db.
	DataDir string
	// Frontend is "embed" (serve the built UI from the binary), "proxy" (dev:
	// forward to Vite) or "none" (API only).
	Frontend string
	ViteURL  string
	// Theme is the folder under themes/ that renders the home and writing
	// pages. Empty leaves them to the React UI.
	Theme      string
	SiteName   string
	OwnerName  string
	Production bool
}

func (c Config) DBPath() string { return filepath.Join(c.DataDir, "dragonprincess.db") }

// Secure reports whether the site is served over HTTPS (cookies, HSTS).
func (c Config) Secure() bool { return c.BaseURL.Scheme == "https" }

// Origin is BaseURL without any path, as browsers send it in the Origin header.
func (c Config) Origin() string { return c.BaseURL.Scheme + "://" + c.BaseURL.Host }

func Load() (Config, error) {
	c := Config{
		Addr:      env("DP_ADDR", ":8080"),
		DataDir:   env("DP_DATA_DIR", "./data"),
		Frontend:  strings.ToLower(env("DP_FRONTEND", "embed")),
		ViteURL:   env("DP_VITE_URL", "http://localhost:5173"),
		Theme:     env("DP_THEME", ""),
		SiteName:  env("DP_SITE_NAME", "dragonprincess.info"),
		OwnerName: env("DP_OWNER_NAME", "owner"),
	}
	raw := env("DP_BASE_URL", "http://localhost:8080")
	u, err := url.Parse(strings.TrimRight(raw, "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return c, fmt.Errorf("DP_BASE_URL must be an absolute http(s) URL, got %q", raw)
	}
	c.BaseURL = u
	c.Production = u.Scheme == "https"
	switch c.Frontend {
	case "embed", "proxy", "none":
	default:
		return c, fmt.Errorf("DP_FRONTEND must be embed, proxy or none, got %q", c.Frontend)
	}
	return c, nil
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}
