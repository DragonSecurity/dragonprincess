package theme

import (
	"bufio"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/DragonSecurity/dragonprincess/themes"
)

func demo() fstest.MapFS {
	f := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	return fstest.MapFS{
		"demo/theme.yaml":             f("name: demo\nversion: 1.0.0\nsettings:\n  - {key: intro, label: Intro, type: text, default: hi}\n"),
		"demo/templates/base.html":    f(`{{define "base"}}<link href="{{asset "a.css"}}">{{block "main" .}}{{end}}{{end}}`),
		"demo/templates/home.html":    f(`{{define "main"}}home {{setting "intro"}} {{.}}{{end}}`),
		"demo/templates/writing.html": f(`{{define "main"}}writing{{end}}`),
		"demo/templates/post.html":    f(`{{define "main"}}post{{end}}`),
		"demo/templates/error.html":   f(`{{define "main"}}error{{end}}`),
		"demo/assets/a.css":           f("a{}"),
		"demo/assets/sub/b.txt":       f("b"),
		"other/assets/secret.txt":     f("other"),
	}
}

func TestRender(t *testing.T) {
	th, err := Open(demo(), "demo", Options{})
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := th.Render(&b, PageHome, "<script>x</script>"); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); !strings.Contains(got, "home hi &lt;script&gt;") ||
		!strings.Contains(got, `href="/theme/demo/a.css?v=`) {
		t.Errorf("got %s", got)
	}
	if th.LiveTag() != "" {
		t.Error("live-reload script in production")
	}
}

func TestOpenRefusesBrokenThemes(t *testing.T) {
	for name, tc := range map[string]struct{ file, data string }{
		"missing manifest":  {"demo/theme.yaml", ""},
		"name mismatch":     {"demo/theme.yaml", "name: nope\nversion: 1.0.0"},
		"no version":        {"demo/theme.yaml", "name: demo"},
		"unknown key":       {"demo/theme.yaml", "name: demo\nversion: 1.0.0\ntypo: 1"},
		"wrong default":     {"demo/theme.yaml", "name: demo\nversion: 1.0.0\nsettings: [{key: a, type: bool, default: hi}]"},
		"missing page":      {"demo/templates/post.html", ""},
		"unparsable page":   {"demo/templates/post.html", "{{if}}"},
		"base without base": {"demo/templates/base.html", "hello"},
	} {
		t.Run(name, func(t *testing.T) {
			fsys := maps.Clone(demo())
			if tc.data == "" {
				delete(fsys, tc.file)
			} else {
				fsys[tc.file] = &fstest.MapFile{Data: []byte(tc.data)}
			}
			if _, err := Open(fsys, "demo", Options{}); err == nil {
				t.Error("opened")
			}
		})
	}
	for _, name := range []string{"", "..", "../demo", "demo/../other", "-", "absent"} {
		if _, err := Open(demo(), name, Options{}); err == nil {
			t.Errorf("opened theme %q", name)
		}
	}
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "/", nil)
	r.URL.Path, r.URL.RawQuery, _ = strings.Cut(path, "?")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAssets(t *testing.T) {
	th, err := Open(demo(), "demo", Options{})
	if err != nil {
		t.Fatal(err)
	}
	hash := th.c.hashes["a.css"]
	for path, want := range map[string]string{
		"/theme/demo/a.css?v=" + hash: "public, max-age=31536000, immutable",
		"/theme/demo/a.css?v=old":     "public, max-age=3600",
		"/theme/demo/sub/b.txt":       "public, max-age=3600",
	} {
		w := get(th, path)
		if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != want {
			t.Errorf("%s: %d %q", path, w.Code, w.Header().Get("Cache-Control"))
		}
	}
	// Only the active theme's assets are reachable.
	for _, path := range []string{
		"/theme/demo/../theme.yaml", "/theme/demo/../templates/home.html", "/theme/demo/theme.yaml",
		"/theme/demo/../../other/assets/secret.txt", "/theme/other/secret.txt",
		"/theme/demo/sub", "/theme/demo/", "/theme/demo", "/theme/", "/theme/demo//a.css",
		"/theme/-/live.js", "/theme/-/events",
	} {
		if w := get(th, path); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
	}
}

func TestLiveReload(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, demo()); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	th, err := Open(os.DirFS(dir), "demo", Options{Live: true, Done: done})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(th)
	defer srv.Close()
	res, err := http.Get(srv.URL + liveEvents)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	lines := bufio.NewScanner(res.Body)
	next := func() string {
		for lines.Scan() {
			if v, ok := strings.CutPrefix(lines.Text(), "data: "); ok {
				return v
			}
		}
		t.Fatal("stream ended")
		return ""
	}
	first := next()
	if !strings.Contains(string(th.LiveTag()), first) {
		t.Error("the page's version is not the stream's first event")
	}

	page := filepath.Join(dir, "demo/templates/home.html")
	if err := os.WriteFile(page, []byte(`{{define "main"}}edited page{{end}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if next() == first {
		t.Error("version did not change")
	}
	var b strings.Builder
	if err := th.Render(&b, PageHome, nil); err != nil || !strings.Contains(b.String(), "edited page") {
		t.Errorf("edit not picked up: %v %s", err, b.String())
	}

	close(done) // shutdown ends the stream
	ended := make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, res.Body); close(ended) }()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Error("stream outlived shutdown")
	}
}

// Every theme in the repository must load from the embedded copy.
func TestShippedThemesOpen(t *testing.T) {
	dirs, err := fs.ReadDir(themes.FS, ".")
	if err != nil || len(dirs) == 0 {
		t.Fatal("no themes embedded", err)
	}
	for _, d := range dirs {
		if _, err := Open(themes.FS, d.Name(), Options{}); err != nil {
			t.Error(err)
		}
	}
}
