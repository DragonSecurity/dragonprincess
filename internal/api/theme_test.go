package api

import (
	"context"
	"html"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/DragonSecurity/dragonprincess/internal/buildinfo"
	"github.com/DragonSecurity/dragonprincess/internal/config"
	"github.com/DragonSecurity/dragonprincess/internal/content"
	"github.com/DragonSecurity/dragonprincess/internal/store"
	"github.com/DragonSecurity/dragonprincess/internal/theme"
	"github.com/DragonSecurity/dragonprincess/themes"
)

// eachTheme runs a test against every theme in the repository, so a new one is
// held to the same promises. react serves the same database without a theme.
func eachTheme(t *testing.T, f func(t *testing.T, themed, react env)) {
	dirs, err := fs.ReadDir(themes.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		t.Run(d.Name(), func(t *testing.T) {
			react := setup(t)
			th, err := theme.Open(themes.FS, d.Name(), theme.Options{})
			if err != nil {
				t.Fatal(err)
			}
			base, _ := url.Parse(origin)
			cfg := config.Config{BaseURL: base, Frontend: "embed", SiteName: "test"}
			h, _ := New(cfg, Deps{Store: react.st, Theme: th})
			f(t, env{h: h, st: react.st}, react)
		})
	}
}

func addPost(t *testing.T, e env, in content.PostInput) {
	t.Helper()
	if _, err := e.st.CreatePost(context.Background(), in); err != nil {
		t.Fatal(err)
	}
}

func fill(t *testing.T, e env) {
	t.Helper()
	ctx := context.Background()
	if _, err := e.st.PutProfile(ctx, content.ProfileInput{
		Name: "Dragon", Headline: "Keeper of the hoard", Location: "Vault", Availability: "Awake", BioMD: "A **bio**.",
		Links:  []content.Link{{Label: "Mail", URL: "mailto:a@example.com"}},
		Skills: []content.SkillGroup{{Name: "Fire", Items: []string{"hot", "hotter"}}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.CreateExperience(ctx, content.ExperienceInput{
		Organization: "Cave Co", Role: "Guard", URL: "https://cave.example", StartDate: "2024-01",
		SummaryMD: "Kept *watch*.", Highlights: []string{"No thefts"}, Stack: []string{"Teeth"},
	}); err != nil {
		t.Fatal(err)
	}
	end := "2023-12"
	if _, err := e.st.CreateExperience(ctx, content.ExperienceInput{
		Organization: "Old Cave", Role: "Hatchling", StartDate: "2020-02", EndDate: &end, Location: "Hills",
	}); err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	for _, in := range []content.ProjectInput{
		{Slug: "lair", Title: "Lair project", Summary: "A home", Stack: []string{"Go"}, Featured: true,
			BodyMD: "A *cave*.", BuildMD: "With **claws**.", LiveURL: "https://lair.example", RepoURL: "https://git.example/lair"},
		{Slug: "nest", Title: "Nest project"},
	} {
		in.Status, in.PublishedAt = content.StatusPublished, &when
		if _, err := e.st.CreateProject(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	addPost(t, e, content.PostInput{Slug: "plain", Title: "Plain post", Summary: "About plain", Tags: []string{"c++ & go"},
		BodyMD: "Some *body*.", Status: content.StatusPublished, PublishedAt: &when})
	addPost(t, e, content.PostInput{Slug: "corner", Title: "Corner post", BodyMD: "Deep.",
		Cornerstone: true, Pinned: true, Status: content.StatusPublished, PublishedAt: &when})
}

func TestThemedPages(t *testing.T) {
	eachTheme(t, func(t *testing.T, e, _ env) {
		// An empty database is the first thing a new site shows.
		for _, p := range []string{"/", "/projects", "/writing", "/cv", "/colophon"} {
			if w := e.do("GET", p, nil); w.Code != http.StatusOK {
				t.Errorf("empty site %s: %d", p, w.Code)
			}
		}
		fill(t, e)
		for p, want := range map[string][]string{
			"/": {"Dragon", "Keeper of the hoard", "Vault", "Awake", "<strong>bio</strong>", "Guard", "Cave Co",
				`href="mailto:a@example.com"`, "hot, hotter", `href="/projects/lair"`,
				`href="/writing/plain"`, `href="/writing/corner"`},
			"/writing":                    {"Plain post", "Corner post", "About plain", "4 March 2026", `datetime="2026-03-04T12:00:00Z"`},
			"/writing/":                   {"Plain post"},
			"/writing?tag=c%2B%2B+%26+go": {"Plain post", "Filed under c++ & go"},
			"/projects":                   {"Lair project", "A home", `href="/projects/lair"`, "Nest project"},
			"/projects/lair": {"<h1>Lair project</h1>", "<em>cave</em>", "<strong>claws</strong>", "4 March 2026",
				`href="https://lair.example"`, `href="https://git.example/lair"`},
			"/projects/nest": {"<h1>Nest project</h1>"},
			"/cv": {"Keeper of the hoard", `href="mailto:a@example.com"`, "hot, hotter", "Jan 2024 to Present", "Guard",
				`href="https://cave.example"`, "<em>watch</em>", "No thefts", "Teeth", "Feb 2020 to Dec 2023, Hills", "Hatchling"},
			"/colophon":      {buildinfo.Get().GoVersion, `href="/api/docs"`},
			"/writing/plain": {"<h1>Plain post</h1>", "<em>body</em>", "1 min read", `href="/writing?tag=c%2b%2b%20%26%20go"`},
		} {
			w := e.do("GET", p, nil)
			if w.Code != http.StatusOK || strings.Contains(w.Body.String(), `id="root"`) {
				t.Errorf("%s: %d, or served by React", p, w.Code)
			}
			body := html.UnescapeString(w.Body.String())
			for _, s := range want {
				if !strings.Contains(body, s) {
					t.Errorf("%s: missing %q", p, s)
				}
			}
		}
		if b := e.do("GET", "/writing?tag=c%2B%2B+%26+go", nil).Body.String(); strings.Contains(b, "Corner post") {
			t.Error("tag filter ignored")
		}
		if b := e.do("GET", "/", nil).Body.String(); strings.Contains(b, "Nest project") {
			t.Error("home shows a project that isn't featured")
		}
		// Everything a page loads has to exist.
		for _, p := range []string{"/", "/cv"} {
			body := e.do("GET", p, nil).Body.String()
			assets := regexp.MustCompile(`"(/theme/[^"]+)"`).FindAllStringSubmatch(body, -1)
			if len(assets) == 0 {
				t.Error("no theme assets linked")
			}
			for _, m := range assets {
				if w := e.do("GET", m[1], nil); w.Code != http.StatusOK {
					t.Errorf("%s: %d", m[1], w.Code)
				}
			}
		}
	})
}

func TestThemeKeepsUnpublishedPrivate(t *testing.T) {
	eachTheme(t, func(t *testing.T, e, _ env) {
		future := time.Now().Add(time.Hour)
		for slug, in := range map[string]content.PostInput{
			"a-draft":   {Status: content.StatusDraft},
			"scheduled": {Status: content.StatusPublished, PublishedAt: &future},
		} {
			in.Slug, in.Title, in.Summary, in.BodyMD = slug, "SECRET title", "SECRET summary", "SECRET body"
			in.Tags, in.Cornerstone, in.Pinned = []string{"secret-tag"}, true, true
			addPost(t, e, in)
			if _, err := e.st.CreateProject(context.Background(), content.ProjectInput{
				Slug: slug, Title: "SECRET project", BodyMD: "SECRET body", BuildMD: "SECRET build", Featured: true, Status: in.Status, PublishedAt: in.PublishedAt,
			}); err != nil {
				t.Fatal(err)
			}
		}
		for p, code := range map[string]int{
			"/": 200, "/writing": 200, "/writing?tag=secret-tag": 200,
			"/writing/a-draft": 404, "/writing/scheduled": 404, "/writing/absent": 404,
			"/projects": 200, "/projects/a-draft": 404, "/projects/scheduled": 404, "/projects/absent": 404,
		} {
			// A session must not widen what the public site shows.
			w := e.do("GET", p, nil, withSession("good"))
			if w.Code != code {
				t.Errorf("%s: status %d, want %d", p, w.Code, code)
			}
			if strings.Contains(w.Body.String(), "SECRET") {
				t.Errorf("%s leaks unpublished content", p)
			}
			if code == 404 && !strings.Contains(w.Body.String(), `content="noindex,nofollow"`) {
				t.Errorf("%s: 404 is indexable", p)
			}
		}
	})
}

func TestThemeEscapesContent(t *testing.T) {
	const evil = `"'></title></script><script>alert(1)</script><img src=x onerror=alert(1)>`
	eachTheme(t, func(t *testing.T, e, _ env) {
		ctx := context.Background()
		// Straight into the store, past the API's validation.
		if _, err := e.st.PutProfile(ctx, content.ProfileInput{
			Name: evil, Headline: evil, Location: evil, Availability: evil, BioMD: evil,
			Links:  []content.Link{{Label: evil, URL: "javascript:alert(1)"}},
			Skills: []content.SkillGroup{{Name: evil, Items: []string{evil}}},
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.st.CreateExperience(ctx, content.ExperienceInput{
			Organization: evil, Role: evil, URL: "javascript:alert(1)", StartDate: "2024-01",
			Location: evil, SummaryMD: evil, Highlights: []string{evil}, Stack: []string{evil},
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.st.CreateProject(ctx, content.ProjectInput{
			Slug: "p", Title: evil, Summary: evil, Stack: []string{evil}, Featured: true, Status: content.StatusPublished,
			BodyMD: evil, BuildMD: evil, LiveURL: "javascript:alert(1)", RepoURL: "javascript:alert(1)",
		}); err != nil {
			t.Fatal(err)
		}
		for _, slug := range []string{"one", "two"} {
			addPost(t, e, content.PostInput{Slug: slug, Title: evil, Summary: evil, BodyMD: evil, Tags: []string{evil},
				Cornerstone: slug == "one", Pinned: slug == "one", Status: content.StatusPublished})
		}
		for _, p := range []string{"/", "/writing", "/writing?tag=" + url.QueryEscape(evil), "/writing/one", "/writing/two",
			"/projects", "/projects/p", "/cv", "/colophon"} {
			w := e.do("GET", p, nil)
			if w.Code != http.StatusOK {
				t.Errorf("%s: %d", p, w.Code)
			}
			for _, bad := range []string{"<script>alert", "<img src=x onerror", `href="javascript:`} {
				if strings.Contains(w.Body.String(), bad) {
					t.Errorf("%s: unescaped %s", p, bad)
				}
			}
		}
	})
}

// seoTags pulls every tag the head template owns out of a page.
func seoTags(body string) []string {
	head, _, _ := strings.Cut(body, "</head>")
	return regexp.MustCompile(`(?s)<title>.*?</title>|<meta (?:name="(?:description|robots|twitter:[a-z]+)"|property=)[^>]*>|`+
		`<link rel="(?:canonical|alternate)"[^>]*>|<script type="application/ld\+json">.*?</script>`).FindAllString(head, -1)
}

func TestThemeSEOMatchesReact(t *testing.T) {
	eachTheme(t, func(t *testing.T, e, react env) {
		fill(t, e)
		for _, p := range []string{"/", "/writing", "/writing/", "/writing?tag=x", "/writing/plain", "/writing/corner", "/writing/absent",
			"/projects", "/projects/lair", "/projects/nest", "/projects/absent", "/cv", "/colophon", "/nope", "/writing/a/b"} {
			a, b := e.do("GET", p, nil), react.do("GET", p, nil)
			got, want := seoTags(a.Body.String()), seoTags(b.Body.String())
			if a.Code != b.Code || len(want) < 8 || !slices.Equal(got, want) {
				t.Errorf("%s: %d vs %d\n got %q\nwant %q", p, a.Code, b.Code, got, want)
			}
		}
		post := strings.Join(seoTags(e.do("GET", "/writing/plain", nil).Body.String()), "\n")
		for _, want := range []string{
			"<title>Plain post · Dragon</title>", `<link rel="canonical" href="` + origin + `/writing/plain">`,
			`<meta name="description" content="About plain">`, `property="og:type" content="article"`, `"@type":"BlogPosting"`,
		} {
			if !strings.Contains(post, want) {
				t.Errorf("post head: missing %s in\n%s", want, post)
			}
		}
	})
}

func TestThemeLeavesOtherRoutesAlone(t *testing.T) {
	eachTheme(t, func(t *testing.T, e, react env) {
		fill(t, e)
		for _, p := range []string{"/admin", "/admin/login", "/nope.png", "/favicon.svg", "/api/posts", "/api/nope", "/sitemap.xml", "/rss.xml", "/robots.txt"} {
			a, b := e.do("GET", p, nil), react.do("GET", p, nil)
			if a.Code != b.Code || a.Body.String() != b.Body.String() {
				t.Errorf("%s differs with a theme: %d vs %d", p, a.Code, b.Code)
			}
		}
		if w := e.do("POST", "/writing", nil); w.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /writing: %d", w.Code)
		}
		if csp := e.do("GET", "/", nil).Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self';") {
			t.Errorf("themed page CSP: %q", csp)
		}
	})
}

func TestThemeUnknownAddress(t *testing.T) {
	eachTheme(t, func(t *testing.T, e, _ env) {
		for _, p := range []string{"/nope", "/projects/absent", "/writing/absent", "/cv/more"} {
			w := e.do("GET", p, nil)
			if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "/theme/") {
				t.Errorf("%s: %d, or not the theme's page", p, w.Code)
			}
		}
	})
}

func TestThemeShowsProvenance(t *testing.T) {
	old := []string{buildinfo.Version, buildinfo.Commit, buildinfo.Repository, buildinfo.Image, buildinfo.RunID}
	set := func(v []string) {
		buildinfo.Version, buildinfo.Commit, buildinfo.Repository, buildinfo.Image, buildinfo.RunID = v[0], v[1], v[2], v[3], v[4]
	}
	t.Cleanup(func() { set(old) })
	commit := strings.Repeat("0123abcd", 5)
	eachTheme(t, func(t *testing.T, e, _ env) {
		set(old)
		if b := e.do("GET", "/colophon", nil).Body.String(); strings.Contains(b, "attestation verify") {
			t.Error("a local build claims to be signed")
		}
		set([]string{"v1.2.3", commit, "owner/site", "ghcr.io/owner/site", "42"})
		p := buildinfo.Get().Provenance
		if p == nil {
			t.Skip("test binary was stamped from a modified checkout")
		}
		b := e.do("GET", "/colophon", nil).Body.String()
		for _, want := range []string{p.CommitURL, p.RunURL, p.VerifyCommand, commit} {
			if !strings.Contains(html.UnescapeString(b), want) {
				t.Errorf("missing %q", want)
			}
		}
	})
}

func TestThemeReportsStoreFailure(t *testing.T) {
	eachTheme(t, func(t *testing.T, e, _ env) {
		_ = e.st.Close()
		for _, p := range []string{"/", "/projects", "/projects/x", "/cv"} {
			w := e.do("GET", p, nil)
			if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "sql") {
				t.Errorf("%s: %d %s", p, w.Code, w.Body)
			}
		}
	})
}

// In development a theme sits in front of Vite, whose HMR websocket connects
// to "/" and must not be answered with the home page.
func TestThemeInFrontOfVite(t *testing.T) {
	vite := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("vite"))
	}))
	defer vite.Close()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	th, err := theme.Open(themes.FS, "brass", theme.Options{Live: true})
	if err != nil {
		t.Fatal(err)
	}
	base, _ := url.Parse(origin)
	h, _ := New(config.Config{BaseURL: base, Frontend: "proxy", ViteURL: vite.URL}, Deps{Store: st, Theme: th})
	e := env{h: h, st: st}

	upgrade := func(r *http.Request) {
		r.Header.Set("Connection", "Upgrade")
		r.Header.Set("Upgrade", "websocket")
	}
	if b := e.do("GET", "/", nil, upgrade).Body.String(); b != "vite" {
		t.Errorf("HMR upgrade on / did not reach Vite: %.80s", b)
	}
	for _, p := range []string{"/admin", "/admin/posts", "/src/main.tsx", "/@vite/client", "/@react-refresh"} {
		if b := e.do("GET", p, nil).Body.String(); b != "vite" {
			t.Errorf("%s did not reach Vite: %.80s", p, b)
		}
	}
	w := e.do("GET", "/", nil)
	if !strings.Contains(w.Body.String(), "/theme/-/live.js") {
		t.Error("no live reload in development")
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self';") {
		t.Error("themes are developed without the production CSP")
	}
}
