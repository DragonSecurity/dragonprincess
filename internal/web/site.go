package web

import (
	"bytes"
	"context"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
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
	Home    *homeView
	Writing *writingView
	Post    *postView
	Status  int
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
	Projects []content.Project // featured
}

type writingView struct {
	Tag         string // set when filtering
	Cornerstone []postView
	Posts       []postView // everything not in Cornerstone
}

type postView struct {
	URL            string
	Title          string
	Summary        string
	Published      time.Time
	ReadingMinutes int
	Cornerstone    bool
	CoverURL       string
	Tags           []tagView
	Body           template.HTML // only on the post page
}

type tagView struct{ Name, URL string }

func viewPost(p content.Post) postView {
	v := postView{
		URL: "/writing/" + p.Slug, Title: p.Title, Summary: p.Summary,
		ReadingMinutes: p.ReadingMinutes, Cornerstone: p.Cornerstone,
	}
	if p.PublishedAt != nil {
		v.Published = *p.PublishedAt
	}
	if p.CoverMediaID != nil {
		v.CoverURL = "/media/" + *p.CoverMediaID
	}
	for _, t := range p.Tags {
		v.Tags = append(v.Tags, tagView{Name: t, URL: "/writing?tag=" + url.QueryEscape(t)})
	}
	return v
}

// site renders the pages a theme owns and passes every other request on.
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

// themedPage names the theme page for a route, or "" if React still owns it.
func themedPage(p string) string {
	if p == "/" {
		return theme.PageHome
	}
	if p == "/writing" {
		return theme.PageWriting
	}
	if slug, ok := strings.CutPrefix(p, "/writing/"); ok && !strings.Contains(slug, "/") {
		return theme.PagePost
	}
	return ""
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
	if h.Projects, err = s.seo.st.ListProjects(ctx, store.Public, store.ProjectFilter{FeaturedOnly: true}); err != nil {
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
