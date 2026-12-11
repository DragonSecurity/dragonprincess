package api

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DragonSecurity/dragonprincess/internal/auth"
	"github.com/DragonSecurity/dragonprincess/internal/config"
	"github.com/DragonSecurity/dragonprincess/internal/content"
	"github.com/DragonSecurity/dragonprincess/internal/store"
)

const origin = "http://localhost:8080"

type env struct {
	h     http.Handler
	st    *store.Store
	token string
}

func setup(t *testing.T) env {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	base, _ := url.Parse(origin)
	cfg := config.Config{BaseURL: base, Frontend: "embed", SiteName: "test", OwnerName: "owner"}
	a, err := auth.New(ctx, st, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateSession(ctx, auth.HashToken("good"), "", auth.SessionTTL); err != nil {
		t.Fatal(err)
	}
	h, _ := New(cfg, Deps{Store: st, Auth: a})
	return env{h: h, st: st, token: "good"}
}

func (e env) do(method, path string, body any, mod ...func(*http.Request)) *httptest.ResponseRecorder {
	var r *http.Request
	if b, ok := body.(*bytes.Buffer); ok {
		r = httptest.NewRequest(method, path, b)
	} else if body != nil {
		j, _ := json.Marshal(body)
		r = httptest.NewRequest(method, path, bytes.NewReader(j))
		r.Header.Set("Content-Type", "application/json")
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	r.Header.Set("Origin", origin)
	for _, m := range mod {
		m(r)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w
}

func withSession(tok string) func(*http.Request) {
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: SessionCookie, Value: tok}) }
}

var project = content.ProjectInput{Slug: "hello", Title: "Hello", Status: content.StatusDraft}

func TestAdminRequiresSession(t *testing.T) {
	e := setup(t)
	for _, tok := range []string{"", "forged"} {
		w := e.do("POST", "/api/admin/projects", project, withSession(tok))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("token %q: status %d, want 401", tok, w.Code)
		}
	}
	if w := e.do("GET", "/api/admin/projects", nil); w.Code != http.StatusUnauthorized {
		t.Errorf("admin list without session: %d", w.Code)
	}
	if w := e.do("POST", "/api/admin/projects", project, withSession(e.token)); w.Code != http.StatusCreated {
		t.Fatalf("with session: %d %s", w.Code, w.Body)
	}
}

func TestCrossOriginWritesRefused(t *testing.T) {
	e := setup(t)
	for _, o := range []string{"https://evil.example", ""} {
		w := e.do("POST", "/api/admin/projects", project, withSession(e.token),
			func(r *http.Request) { r.Header.Set("Origin", o) })
		if w.Code != http.StatusForbidden {
			t.Errorf("origin %q: status %d, want 403", o, w.Code)
		}
	}
	// login CSRF: no cookie involved, still refused
	w := e.do("POST", "/api/auth/login/begin", nil, func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") })
	if w.Code != http.StatusForbidden {
		t.Errorf("cross-origin login begin: %d", w.Code)
	}
}

func TestDraftIsNotPublic(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/admin/projects", project, withSession(e.token))
	if w := e.do("GET", "/api/projects/hello", nil); w.Code != http.StatusNotFound {
		t.Fatalf("draft via public API: %d", w.Code)
	}
	if w := e.do("GET", "/projects/hello", nil); w.Code != http.StatusNotFound {
		t.Fatalf("draft via SPA route: %d", w.Code)
	}
}

func TestValidationRejectsJavascriptURL(t *testing.T) {
	e := setup(t)
	in := project
	in.RepoURL = "javascript:alert(1)"
	if w := e.do("POST", "/api/admin/projects", in, withSession(e.token)); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("javascript: URL accepted: %d", w.Code)
	}
}

func upload(e env, data []byte) *httptest.ResponseRecorder {
	return uploadNamed(e, "x.png", data)
}

func uploadNamed(e env, name string, data []byte) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", name)
	_, _ = fw.Write(data)
	_ = mw.Close()
	return e.do("POST", "/api/admin/media", &buf, withSession(e.token),
		func(r *http.Request) { r.Header.Set("Content-Type", mw.FormDataContentType()) })
}

func TestUploadSniffsContent(t *testing.T) {
	e := setup(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	if w := upload(e, svg); w.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("svg upload: %d %s", w.Code, w.Body)
	}
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
	w := upload(e, png)
	if w.Code != http.StatusCreated {
		t.Fatalf("png upload: %d %s", w.Code, w.Body)
	}
	var m content.Media
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	got := e.do("GET", "/media/"+m.ID, nil)
	if got.Code != 200 || got.Header().Get("Content-Type") != "image/png" ||
		!strings.Contains(got.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("serve media: %d %v", got.Code, got.Header())
	}
}

func zipDoc(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"[Content_Types].xml", "word/document.xml", "word/vbaProject.bin"} {
		body, ok := parts[name]
		if !ok {
			continue
		}
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	return buf.Bytes()
}

const docxTypes = `<Types><Override ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`

func TestDocumentUploadIsADownload(t *testing.T) {
	e := setup(t)
	docx := zipDoc(t, map[string]string{"[Content_Types].xml": docxTypes, "word/document.xml": "<w:document/>"})

	// The client's name is cleaned (multipart already escapes CR/LF; quotes,
	// colons and paths go here; raw CR/LF is covered in attach) and the
	// extension comes from the content.
	w := uploadNamed(e, "../Job \"Record\"\r\nX-Evil: 1.exe", docx)
	if w.Code != http.StatusCreated {
		t.Fatalf("docx upload: %d %s", w.Code, w.Body)
	}
	var m content.Media
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	if m.ContentType != "application/vnd.openxmlformats-officedocument.wordprocessingml.document" ||
		m.Filename != "Job Record 0D 0AX-Evil 1.docx" {
		t.Fatalf("stored as %q named %q", m.ContentType, m.Filename)
	}

	got := e.do("GET", "/media/"+m.ID, nil)
	h := got.Header()
	if got.Code != 200 || h.Get("Content-Disposition") != `attachment; filename="Job Record 0D 0AX-Evil 1.docx"` ||
		h.Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(h.Get("Content-Security-Policy"), "sandbox") ||
		h.Get("X-Evil") != "" {
		t.Fatalf("serve document: %d %v", got.Code, h)
	}

	// A document cannot stand in for a cover image.
	in := content.PostInput{Slug: "p", Title: "P", Status: content.StatusDraft, CoverMediaID: &m.ID}
	if w := e.do("POST", "/api/admin/posts", in, withSession(e.token)); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("document as cover: %d %s", w.Code, w.Body)
	}
}

func TestDocumentUploadRefusesActiveContent(t *testing.T) {
	e := setup(t)
	for name, data := range map[string][]byte{
		"macros.docx": zipDoc(t, map[string]string{"[Content_Types].xml": docxTypes,
			"word/document.xml": "<w:document/>", "word/vbaProject.bin": "VBA"}),
		"script.pdf":   []byte("%PDF-1.7\n1 0 obj << /OpenAction << /S /JavaScript /JS (app.alert(1)) >> >> endobj\n%%EOF\n"),
		"page.pdf":     []byte("<html><script>alert(1)</script></html>"),
		"tool.exe.pdf": append([]byte("MZ\x90\x00"), make([]byte, 64)...),
	} {
		if w := uploadNamed(e, name, data); w.Code != http.StatusUnsupportedMediaType {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	if items := e.do("GET", "/api/admin/media", nil, withSession(e.token)); strings.Contains(items.Body.String(), `"id"`) {
		t.Errorf("a refused upload was stored: %s", items.Body)
	}
}

func TestMetaInjectionIsEscaped(t *testing.T) {
	e := setup(t)
	evil := `</title><script>alert(1)</script>`
	in := content.ProjectInput{Slug: "evil", Title: evil, Summary: `"><img src=x onerror=alert(1)>`,
		Status: content.StatusPublished}
	if w := e.do("POST", "/api/admin/projects", in, withSession(e.token)); w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	w := e.do("GET", "/projects/evil", nil, func(r *http.Request) { r.Header.Set("Accept", "text/html") })
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	body := w.Body.String()
	for _, bad := range []string{"<script>alert(1)", "<img src=x", `</script><script>`} {
		if strings.Contains(body, bad) {
			t.Errorf("unescaped %q in head:\n%s", bad, body)
		}
	}
	if !strings.Contains(body, `"@type":"CreativeWork"`) {
		t.Errorf("JSON-LD missing:\n%s", body)
	}
}

func TestSitemapListsOnlyPublished(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/admin/posts", content.PostInput{Slug: "pub", Title: "P", Status: content.StatusPublished}, withSession(e.token))
	e.do("POST", "/api/admin/posts", content.PostInput{Slug: "secret", Title: "S", Status: content.StatusDraft}, withSession(e.token))
	body := e.do("GET", "/sitemap.xml", nil).Body.String()
	if !strings.Contains(body, "/writing/pub") || strings.Contains(body, "secret") {
		t.Fatalf("sitemap:\n%s", body)
	}
	rss := e.do("GET", "/rss.xml", nil).Body.String()
	if !strings.Contains(rss, "/writing/pub") || strings.Contains(rss, "secret") {
		t.Fatalf("rss:\n%s", rss)
	}
}
