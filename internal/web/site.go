package web

import (
	"bytes"
	"context"
	"html/template"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/DragonSecurity/dragonprincess/internal/buildinfo"
	"github.com/DragonSecurity/dragonprincess/internal/content"
	"github.com/DragonSecurity/dragonprincess/internal/markdown"
	"github.com/DragonSecurity/dragonprincess/internal/store"
	"github.com/DragonSecurity/dragonprincess/internal/theme"
)

// The types below are what a theme's templates see: themes/README.md documents
// them. They are built from store.Public reads only. A template.HTML field
// is printed unescaped, so fill one only from markdown.Render, which
// sanitizes, or from headTmpl, which escapes.

type pageView struct {
	Head    template.HTML // SEO tags; goes inside <head>
	Section string        // first path segment, for marking the current nav item
	Site    siteView
	// One of these is set, depending on the page.
	Home     *homeView
	Projects *projectsView
	Project  *projectView
	Writing  *writingView
	Post     *postView
	CV       *cvView
	Colophon *colophonView
	Status   int
}

type siteView struct {
	Name   string
	Year   int
	Commit string // short; "+dirty" when built from a modified checkout
}

type homeView struct {
	Profile  content.Profile
	Bio      template.HTML
	Current  *content.Experience // the role without an end date
	Pinned   []postView
	Recent   []postView
	Projects []projectView // featured
}

type projectsView struct {
	Projects []projectView
}

type projectView struct {
	Slug      string
	Title     string
	Summary   string
	Published time.Time
	CoverURL  string
	LiveURL   string
	RepoURL   string
	Stack     []string
	Body      template.HTML // only on the project page, like Build
	Build     template.HTML // "How I built it"
}

type writingView struct {
	Tag         string // set when filtering
	Cornerstone []postView
	Posts       []postView // everything not in Cornerstone
}

type postView struct {
	Slug           string
	Title          string
	Summary        string
	Published      time.Time
	ReadingMinutes int
	Cornerstone    bool
	CoverURL       string
	Tags           []string
	Body           template.HTML // only on the post page
}

type cvView struct {
	Profile content.Profile
	Roles   []roleView // current roles first
}

type roleView struct {
	Role         string
	Organization string
	URL          string
	Location     string
	Start        time.Time
	End          time.Time
	Current      bool // no end date
	Summary      template.HTML
	Highlights   []string
	Stack        []string
}

type colophonView struct {
	Build     buildinfo.BuildInfo
	Committed time.Time // zero when the build doesn't know
}

func viewProject(p content.Project) projectView {
	v := projectView{
		Slug: p.Slug, Title: p.Title, Summary: p.Summary,
		LiveURL: p.LiveURL, RepoURL: p.RepoURL, Stack: p.Stack,
	}
	if p.PublishedAt != nil {
		v.Published = *p.PublishedAt
	}
	if p.CoverMediaID != nil {
		v.CoverURL = "/media/" + *p.CoverMediaID
	}
	return v
}

func viewRole(e content.Experience) roleView {
	v := roleView{
		Role: e.Role, Organization: e.Organization, URL: e.URL, Location: e.Location,
		Current: e.EndDate == nil, Summary: template.HTML(markdown.Render(e.SummaryMD)),
		Highlights: e.Highlights, Stack: e.Stack,
	}
	// The API only accepts YYYY-MM. Anything else prints as no date.
	v.Start, _ = time.Parse("2006-01", e.StartDate)
	if e.EndDate != nil {
		v.End, _ = time.Parse("2006-01", *e.EndDate)
	}
	return v
}

func viewPost(p content.Post) postView {
	v := postView{
		Slug: p.Slug, Title: p.Title, Summary: p.Summary,
		ReadingMinutes: p.ReadingMinutes, Cornerstone: p.Cornerstone, Tags: p.Tags,
	}
	if p.PublishedAt != nil {
		v.Published = *p.PublishedAt
	}
	if p.CoverMediaID != nil {
		v.CoverURL = "/media/" + *p.CoverMediaID
	}
	return v
}

// site renders the public pages and passes every other request on.
type site struct {
	th   *theme.Theme
	seo  *seo
	next http.Handler
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := path.Clean(r.URL.Path)
	if strings.HasPrefix(p, theme.AssetPrefix) {
		s.th.ServeHTTP(w, r)
		return
	}
	if p == "/index.html" {
		p = "/"
	}
	page := themedPage(p)
	// Vite's HMR websocket connects to "/", so upgrades are never ours.
	if page == "" || r.Header.Get("Upgrade") != "" ||
		(r.Method != http.MethodGet && r.Method != http.MethodHead) {
		s.next.ServeHTTP(w, r)
		return
	}

	ctx := r.Context()
	view, err := s.load(ctx, page, p, r.URL.Query().Get("tag"))
	meta := s.seo.resolve(ctx, p)
	if err != nil {
		meta = s.seo.notFound(meta, err)
	}
	if meta.Status != http.StatusOK {
		page = theme.PageError
	}
	if meta.Status >= http.StatusInternalServerError {
		slog.Error("load themed page", "path", p, "err", err)
	}
	view.Status = meta.Status

	var buf bytes.Buffer
	err = headTmpl.Execute(&buf, meta)
	if err == nil {
		view.Head = template.HTML(buf.String()) + s.th.LiveTag()
		buf.Reset()
		err = s.th.Render(&buf, page, view)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	// Already set in production. Vite's pages go without it in development,
	// but a theme that would break under it should break there too.
	w.Header().Set("Content-Security-Policy", CSP)
	if err != nil {
		slog.Error("render themed page", "path", p, "err", err)
		s.renderError(w, err)
		return
	}
	w.WriteHeader(meta.Status)
	_, _ = w.Write(buf.Bytes())
}

// themedPage names the theme page for a route, or "" if it isn't the theme's:
// the admin, the API, and files. An unknown address gets the error page.
func themedPage(p string) string {
	switch p {
	case "/":
		return theme.PageHome
	case "/projects":
		return theme.PageProjects
	case "/writing":
		return theme.PageWriting
	case "/cv":
		return theme.PageCV
	case "/colophon":
		return theme.PageColophon
	}
	section, rest, _ := strings.Cut(strings.TrimPrefix(p, "/"), "/")
	if rest != "" && !strings.Contains(rest, "/") {
		switch section {
		case "projects":
			return theme.PageProject
		case "writing":
			return theme.PagePost
		}
	}
	// Vite's own endpoints (/@vite/client, /__open-in-editor) have no extension.
	if section == "admin" || section == "api" || path.Ext(p) != "" ||
		strings.HasPrefix(p, "/@") || strings.HasPrefix(p, "/__") {
		return ""
	}
	return theme.PageError
}

func (s *site) load(ctx context.Context, page, p, tag string) (pageView, error) {
	section, _, _ := strings.Cut(strings.TrimPrefix(p, "/"), "/")
	b := buildinfo.Get()
	v := pageView{Section: section, Site: siteView{Year: time.Now().Year(), Commit: b.Commit[:min(7, len(b.Commit))]}}
	if v.Site.Commit != "" && b.Modified {
		v.Site.Commit += "+dirty"
	}
	prof, err := s.seo.st.GetProfile(ctx)
	if err != nil {
		return v, err
	}
	v.Site.Name = prof.Name

	switch page {
	case theme.PageHome:
		v.Home, err = s.loadHome(ctx, prof)
	case theme.PageProjects:
		v.Projects = &projectsView{}
		v.Projects.Projects, err = s.loadProjects(ctx, store.ProjectFilter{})
	case theme.PageProject:
		var proj content.Project
		proj, err = s.seo.st.GetProjectBySlug(ctx, store.Public, strings.TrimPrefix(p, "/projects/"))
		if err == nil {
			pv := viewProject(proj)
			pv.Body = template.HTML(markdown.Render(proj.BodyMD))
			pv.Build = template.HTML(markdown.Render(proj.BuildMD))
			v.Project = &pv
		}
	case theme.PageCV:
		var jobs []content.Experience
		jobs, err = s.seo.st.ListExperience(ctx)
		v.CV = &cvView{Profile: prof}
		for _, e := range jobs {
			v.CV.Roles = append(v.CV.Roles, viewRole(e))
		}
	case theme.PageColophon:
		v.Colophon = &colophonView{Build: b}
		v.Colophon.Committed, _ = time.Parse(time.RFC3339, b.BuiltAt)
	case theme.PageWriting:
		v.Writing, err = s.loadWriting(ctx, tag)
	case theme.PagePost:
		var post content.Post
		post, err = s.seo.st.GetPostBySlug(ctx, store.Public, strings.TrimPrefix(p, "/writing/"))
		if err == nil {
			pv := viewPost(post)
			pv.Body = template.HTML(markdown.Render(post.BodyMD))
			v.Post = &pv
		}
	}
	return v, err
}

func (s *site) loadHome(ctx context.Context, prof content.Profile) (*homeView, error) {
	h := &homeView{Profile: prof, Bio: template.HTML(markdown.Render(prof.BioMD))}
	pinned, err := s.seo.st.ListPosts(ctx, store.Public, store.PostFilter{Pinned: true})
	if err != nil {
		return nil, err
	}
	for _, p := range pinned {
		h.Pinned = append(h.Pinned, viewPost(p))
	}
	latest, err := s.seo.st.ListPosts(ctx, store.Public, store.PostFilter{Limit: 8})
	if err != nil {
		return nil, err
	}
	// Pinned posts already have their own section; keep them out of "Recent".
	for _, p := range latest {
		if !p.Pinned && len(h.Recent) < 4 {
			h.Recent = append(h.Recent, viewPost(p))
		}
	}
	if h.Projects, err = s.loadProjects(ctx, store.ProjectFilter{FeaturedOnly: true}); err != nil {
		return nil, err
	}
	jobs, err := s.seo.st.ListExperience(ctx)
	if err != nil {
		return nil, err
	}
	for i := range jobs {
		if jobs[i].EndDate == nil {
			h.Current = &jobs[i]
			break
		}
	}
	return h, nil
}

func (s *site) loadProjects(ctx context.Context, f store.ProjectFilter) ([]projectView, error) {
	projects, err := s.seo.st.ListProjects(ctx, store.Public, f)
	views := make([]projectView, 0, len(projects))
	for _, p := range projects {
		views = append(views, viewProject(p))
	}
	return views, err
}

func (s *site) loadWriting(ctx context.Context, tag string) (*writingView, error) {
	posts, err := s.seo.st.ListPosts(ctx, store.Public, store.PostFilter{Tag: tag})
	if err != nil {
		return nil, err
	}
	v := &writingView{Tag: tag}
	for _, p := range posts {
		// A filtered list stays in one piece.
		if p.Cornerstone && tag == "" {
			v.Cornerstone = append(v.Cornerstone, viewPost(p))
		} else {
			v.Posts = append(v.Posts, viewPost(p))
		}
	}
	return v, nil
}

var liveErrorTmpl = template.Must(template.New("error").Parse(
	`<!doctype html><meta charset="utf-8"><title>Theme error</title>{{.Tag}}<h1>Theme error</h1><pre>{{.Err}}</pre>`))

// renderError reports a broken template. The detail is for whoever is editing
// the theme; visitors never see it.
func (s *site) renderError(w http.ResponseWriter, err error) {
	if !s.th.Live() {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusInternalServerError)
	_ = liveErrorTmpl.Execute(w, struct {
		Tag template.HTML
		Err string
	}{s.th.LiveTag(), err.Error()})
}
