// Package theme renders public pages from a theme folder: theme.yaml,
// templates/ (Go html/template) and assets/. Themes are first-party code kept
// in this repository, so they are trusted; the content they print is not, and
// html/template escapes it for its context.
//
// The engine knows nothing about the CMS. Callers hand Render finished view
// data, so a template has no way to query for a draft.
package theme

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// AssetPrefix is where theme files are served: /theme/<name>/<path>.
const AssetPrefix = "/theme/"

// Pages every theme must provide, as templates/<page>.html.
const (
	PageHome     = "home"
	PageProjects = "projects"
	PageProject  = "project"
	PageWriting  = "writing"
	PagePost     = "post"
	PageCV       = "cv"
	PageColophon = "colophon"
	PageError    = "error"
)

var requiredPages = []string{
	PageHome, PageProjects, PageProject, PageWriting, PagePost, PageCV, PageColophon, PageError,
}

var nameRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Manifest is theme.yaml.
type Manifest struct {
	Name     string    `yaml:"name"`
	Version  string    `yaml:"version"`
	Settings []Setting `yaml:"settings"`
}

// Setting is a value a theme lets its owner change. Templates read it with
// {{setting "key"}}. Until the admin can store choices, that is the default.
type Setting struct {
	Key     string `yaml:"key"`
	Label   string `yaml:"label"`
	Type    string `yaml:"type"` // text or bool
	Default any    `yaml:"default"`
}

func (s Setting) validate() error {
	var ok bool
	switch s.Type {
	case "text":
		_, ok = s.Default.(string)
	case "bool":
		_, ok = s.Default.(bool)
	default:
		return fmt.Errorf("setting %q: type must be text or bool, got %q", s.Key, s.Type)
	}
	if s.Key == "" || !ok {
		return fmt.Errorf("setting %q: needs a key and a %s default", s.Key, s.Type)
	}
	return nil
}

type Options struct {
	// Live re-reads the theme on every request and reloads open pages when a
	// file changes. For development.
	Live bool
	// Done ends live-reload streams, which would otherwise hold up shutdown.
	Done <-chan struct{}
}

type Theme struct {
	name string
	fsys fs.FS
	opts Options
	c    *compiled // what Open loaded; unused when live
}

// compiled is a theme folder, read and parsed.
type compiled struct {
	manifest Manifest
	pages    map[string]*template.Template
	hashes   map[string]string // asset path → short content hash
}

// Open loads the theme in the folder called name. A missing, incomplete or
// unparsable theme is an error here, so it stops the server from starting
// instead of breaking pages later.
func Open(themes fs.FS, name string, opts Options) (*Theme, error) {
	if !nameRe.MatchString(name) {
		return nil, fmt.Errorf("invalid theme name %q", name)
	}
	fsys, err := fs.Sub(themes, name)
	if err != nil {
		return nil, err
	}
	t := &Theme{name: name, fsys: fsys, opts: opts}
	if t.c, err = t.compile(); err != nil {
		return nil, fmt.Errorf("theme %q: %w", name, err)
	}
	return t, nil
}

func (t *Theme) current() (*compiled, error) {
	if t.opts.Live {
		return t.compile()
	}
	return t.c, nil
}

// Render writes one page. Callers should buffer: a template that fails
// half-way has already written its first half.
func (t *Theme) Render(w io.Writer, page string, data any) error {
	c, err := t.current()
	if err != nil {
		return err
	}
	tmpl, ok := c.pages[page]
	if !ok {
		return fmt.Errorf("theme %q has no page %q", t.name, page)
	}
	return tmpl.ExecuteTemplate(w, "base", data)
}

func (t *Theme) compile() (*compiled, error) {
	c := &compiled{pages: map[string]*template.Template{}, hashes: map[string]string{}}

	raw, err := fs.ReadFile(t.fsys, "theme.yaml")
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&c.manifest); err != nil {
		return nil, fmt.Errorf("theme.yaml: %w", err)
	}
	if c.manifest.Name != t.name {
		return nil, fmt.Errorf("theme.yaml: name %q does not match the folder", c.manifest.Name)
	}
	if c.manifest.Version == "" {
		return nil, errors.New("theme.yaml: version is required")
	}
	settings := map[string]any{}
	for _, s := range c.manifest.Settings {
		if err := s.validate(); err != nil {
			return nil, fmt.Errorf("theme.yaml: %w", err)
		}
		settings[s.Key] = s.Default
	}

	err = fs.WalkDir(t.fsys, "assets", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(t.fsys, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		c.hashes[strings.TrimPrefix(p, "assets/")] = hex.EncodeToString(sum[:6])
		return nil
	})
	if err != nil {
		return nil, err
	}

	base := template.New("").Option("missingkey=error").Funcs(template.FuncMap{
		// asset links a file in assets/, versioned by its content so it can
		// be cached forever.
		"asset": func(p string) (string, error) {
			h, ok := c.hashes[p]
			if !ok {
				return "", fmt.Errorf("no asset %q", p)
			}
			return AssetPrefix + t.name + "/" + p + "?v=" + h, nil
		},
		"setting": func(key string) (any, error) {
			v, ok := settings[key]
			if !ok {
				return nil, fmt.Errorf("theme.yaml declares no setting %q", key)
			}
			return v, nil
		},
		"date":    func(d time.Time) string { return formatTime(d, "2 January 2006") },
		"month":   func(d time.Time) string { return formatTime(d, "Jan 2006") },
		"isodate": func(d time.Time) string { return formatTime(d, time.RFC3339) },
		"join":    func(items []string) string { return strings.Join(items, ", ") },
	})
	if base, err = base.ParseFS(t.fsys, "templates/base.html"); err != nil {
		return nil, err
	}
	partials, err := fs.Glob(t.fsys, "templates/partials/*.html")
	if err != nil {
		return nil, err
	}
	if len(partials) > 0 {
		if base, err = base.ParseFS(t.fsys, partials...); err != nil {
			return nil, err
		}
	}
	files, err := fs.Glob(t.fsys, "templates/*.html")
	if err != nil {
		return nil, err
	}
	// Each page gets its own copy of the layout, so every page can define
	// "main" without overwriting another's.
	for _, f := range files {
		name := strings.TrimSuffix(path.Base(f), ".html")
		if name == "base" {
			continue
		}
		page, err := base.Clone()
		if err != nil {
			return nil, err
		}
		if c.pages[name], err = page.ParseFS(t.fsys, f); err != nil {
			return nil, err
		}
	}
	if base.Lookup("base") == nil {
		return nil, errors.New(`templates/base.html must define "base"`)
	}
	for _, p := range requiredPages {
		if c.pages[p] == nil {
			return nil, fmt.Errorf("templates/%s.html is missing", p)
		}
	}
	return c, nil
}

func formatTime(d time.Time, layout string) string {
	if d.IsZero() {
		return ""
	}
	return d.UTC().Format(layout)
}

// ServeHTTP serves the theme's assets, and the live-reload endpoints when
// live. Only assets/ is reachable: never theme.yaml, the templates or another
// theme.
func (t *Theme) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, AssetPrefix)
	if t.opts.Live && slices.Contains([]string{liveScript, liveEvents}, r.URL.Path) {
		t.serveLive(w, r)
		return
	}
	name, ok := strings.CutPrefix(rest, t.name+"/")
	if !ok || !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, err := fs.ReadFile(t.fsys, "assets/"+name)
	if err != nil { // missing, or a directory
		http.NotFound(w, r)
		return
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:6])
	cache := "public, max-age=3600"
	switch {
	case t.opts.Live:
		cache = "no-cache"
	case r.URL.Query().Get("v") == hash:
		cache = "public, max-age=31536000, immutable"
	}
	w.Header().Set("Cache-Control", cache)
	w.Header().Set("ETag", `"`+hash+`"`)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}
