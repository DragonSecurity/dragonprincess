package web

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/DragonSecurity/dragonprincess/internal/config"
	"github.com/DragonSecurity/dragonprincess/internal/content"
	"github.com/DragonSecurity/dragonprincess/internal/markdown"
	"github.com/DragonSecurity/dragonprincess/internal/store"
)

// Meta is everything that goes into <head> for one route.
type Meta struct {
	Status      int
	Title       string
	Description string
	Canonical   string
	Image       string
	Type        string // og:type
	SiteName    string
	NoIndex     bool
	Published   *time.Time
	JSONLD      any
}

// html/template escapes every value for its context, including the JSON-LD
// script body, so CMS text cannot break out of the head.
var headTmpl = template.Must(template.New("head").Parse(`
<title>{{.Title}}</title>
<meta name="description" content="{{.Description}}">
{{if .NoIndex}}<meta name="robots" content="noindex,nofollow">{{else}}<link rel="canonical" href="{{.Canonical}}">{{end}}
<meta property="og:site_name" content="{{.SiteName}}">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Description}}">
<meta property="og:type" content="{{.Type}}">
<meta property="og:url" content="{{.Canonical}}">
{{if .Image}}<meta property="og:image" content="{{.Image}}">
<meta name="twitter:card" content="summary_large_image">{{else}}<meta name="twitter:card" content="summary">{{end}}
{{if .Published}}<meta property="article:published_time" content="{{.Published.Format "2006-01-02T15:04:05Z07:00"}}">{{end}}
<link rel="alternate" type="application/rss+xml" title="{{.SiteName}}" href="/rss.xml">
{{if .JSONLD}}<script type="application/ld+json">{{.JSONLD}}</script>{{end}}
`))

type seo struct {
	cfg config.Config
	st  *store.Store
}

func (s *seo) abs(p string) string { return s.cfg.Origin() + p }

func (s *seo) mediaURL(id *string) string {
	if id == nil {
		return ""
	}
	return s.abs("/media/" + *id)
}

// resolve maps a UI route to its head tags. Unknown routes and missing
// content get a real 404 status even though the SPA still renders.
func (s *seo) resolve(ctx context.Context, p string) Meta {
	prof, _ := s.st.GetProfile(ctx)
	name := prof.Name
	if name == "" {
		name = s.cfg.SiteName
	}
	m := Meta{
		Status: http.StatusOK, SiteName: s.cfg.SiteName, Type: "website",
		Canonical: s.abs(p), Image: s.mediaURL(prof.AvatarMediaID),
		Title:       name,
		Description: firstNonEmpty(prof.Headline, markdown.PlainText(prof.BioMD, 160)),
	}
	person := map[string]any{
		"@context": "https://schema.org", "@type": "Person", "name": name,
		"jobTitle": prof.Headline, "url": s.abs("/"), "sameAs": linkURLs(prof.Links),
	}
	titled := func(t string) string { return t + " · " + name }

	seg := strings.Split(strings.Trim(p, "/"), "/")
	switch {
	case p == "/":
		if prof.Headline != "" {
			m.Title = name + " — " + prof.Headline
		}
		m.Description = firstNonEmpty(markdown.PlainText(prof.BioMD, 160), prof.Headline)
		m.JSONLD = person
	case p == "/projects":
		m.Title, m.Description = titled("Projects"), "Things "+name+" has built, and how."
	case p == "/writing":
		m.Title, m.Description = titled("Writing"), "Notes and essays by "+name+"."
	case p == "/cv":
		m.Title, m.Description = titled("CV"), "Experience and skills of "+name+"."
		m.Type, m.JSONLD = "profile", person
	case p == "/colophon":
		m.Title = titled("How this site is built")
		m.Description = "A Go binary with a Huma headless CMS, SQLite, and an embedded React UI on a generated SDK."
	case len(seg) == 2 && seg[0] == "projects":
		proj, err := s.st.GetProjectBySlug(ctx, store.Public, seg[1])
		if err != nil {
			return s.notFound(m, err)
		}
		m.Title, m.Description = titled(proj.Title), proj.Summary
		m.Image = firstNonEmpty(s.mediaURL(proj.CoverMediaID), m.Image)
		m.Type, m.Published = "article", proj.PublishedAt
		m.JSONLD = map[string]any{
			"@context": "https://schema.org", "@type": "CreativeWork", "name": proj.Title,
			"description": proj.Summary, "url": m.Canonical, "author": person,
			"keywords": strings.Join(proj.Stack, ", "),
		}
	case len(seg) == 2 && seg[0] == "writing":
		post, err := s.st.GetPostBySlug(ctx, store.Public, seg[1])
		if err != nil {
			return s.notFound(m, err)
		}
		m.Title = titled(post.Title)
		m.Description = firstNonEmpty(post.Summary, markdown.PlainText(post.BodyMD, 160))
		m.Image = firstNonEmpty(s.mediaURL(post.CoverMediaID), m.Image)
		m.Type, m.Published = "article", post.PublishedAt
		ld := map[string]any{
			"@context": "https://schema.org", "@type": "BlogPosting", "headline": post.Title,
			"description": m.Description, "url": m.Canonical, "author": person,
			"keywords": strings.Join(post.Tags, ", "), "dateModified": post.UpdatedAt,
		}
		if post.PublishedAt != nil {
			ld["datePublished"] = post.PublishedAt
		}
		m.JSONLD = ld
	case seg[0] == "admin":
		m.Title, m.NoIndex = titled("Admin"), true
	default:
		return s.notFound(m, store.ErrNotFound)
	}
	return m
}

func (s *seo) notFound(m Meta, err error) Meta {
	m.Status, m.NoIndex, m.JSONLD = http.StatusNotFound, true, nil
	m.Title = "Not found · " + m.SiteName
	if !errors.Is(err, store.ErrNotFound) {
		m.Status = http.StatusInternalServerError
	}
	return m
}

func (s *seo) robots(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nDisallow: /admin\nDisallow: /api/\n\nSitemap: %s\n", s.abs("/sitemap.xml"))
}

func (s *seo) sitemap(w http.ResponseWriter, r *http.Request) {
	type u struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod,omitempty"`
	}
	urls := []u{{Loc: s.abs("/")}, {Loc: s.abs("/projects")}, {Loc: s.abs("/writing")},
		{Loc: s.abs("/cv")}, {Loc: s.abs("/colophon")}}
	projects, err := s.st.ListProjects(r.Context(), store.Public, store.ProjectFilter{})
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	for _, p := range projects {
		urls = append(urls, u{s.abs("/projects/" + p.Slug), p.UpdatedAt.Format("2006-01-02")})
	}
	posts, err := s.st.ListPosts(r.Context(), store.Public, store.PostFilter{})
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	for _, p := range posts {
		urls = append(urls, u{s.abs("/writing/" + p.Slug), p.UpdatedAt.Format("2006-01-02")})
	}
	writeXML(w, "application/xml", struct {
		XMLName xml.Name `xml:"urlset"`
		NS      string   `xml:"xmlns,attr"`
		URLs    []u      `xml:"url"`
	}{NS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: urls})
}

func (s *seo) rss(w http.ResponseWriter, r *http.Request) {
	type item struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		GUID        string `xml:"guid"`
		Description string `xml:"description"`
		PubDate     string `xml:"pubDate,omitempty"`
	}
	posts, err := s.st.ListPosts(r.Context(), store.Public, store.PostFilter{Limit: 50})
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	prof, _ := s.st.GetProfile(r.Context())
	items := make([]item, 0, len(posts))
	for _, p := range posts {
		link := s.abs("/writing/" + p.Slug)
		it := item{Title: p.Title, Link: link, GUID: link, Description: postSummary(p)}
		if p.PublishedAt != nil {
			it.PubDate = p.PublishedAt.Format(time.RFC1123Z)
		}
		items = append(items, it)
	}
	type channel struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description"`
		Items       []item `xml:"item"`
	}
	writeXML(w, "application/rss+xml", struct {
		XMLName xml.Name `xml:"rss"`
		Version string   `xml:"version,attr"`
		Channel channel  `xml:"channel"`
	}{Version: "2.0", Channel: channel{
		Title: firstNonEmpty(prof.Name, s.cfg.SiteName) + " — Writing", Link: s.abs("/writing"),
		Description: firstNonEmpty(prof.Headline, s.cfg.SiteName), Items: items,
	}})
}

func postSummary(p content.Post) string {
	return firstNonEmpty(p.Summary, markdown.PlainText(p.BodyMD, 300))
}

func writeXML(w http.ResponseWriter, ct string, v any) {
	w.Header().Set("Content-Type", ct+"; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=900")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(v)
}

func linkURLs(links []content.Link) []string {
	out := make([]string, 0, len(links))
	for _, l := range links {
		if strings.HasPrefix(l.URL, "http") {
			out = append(out, l.URL)
		}
	}
	return out
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
