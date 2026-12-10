package api

import (
	"bytes"
	"context"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/DragonSecurity/dragonprincess/internal/buildinfo"
	"github.com/DragonSecurity/dragonprincess/internal/content"
	"github.com/DragonSecurity/dragonprincess/internal/markdown"
	"github.com/DragonSecurity/dragonprincess/internal/store"
)

// List is every collection response. Huma names the schemas ListProject,
// ListPost and so on, and those names become the SDK's TypeScript types.
type List[T any] struct {
	Items []T `json:"items" nullable:"false"`
}

type (
	bodyOut[T any] struct{ Body T }
	ProfileOutput  = bodyOut[content.Profile]
	SlugInput      struct {
		Slug string `path:"slug" maxLength:"80" pattern:"^[a-z0-9]+(?:-[a-z0-9]+)*$"`
	}
)

func list[T any](items []T, err error) (*bodyOut[List[T]], error) {
	return &bodyOut[List[T]]{Body: List[T]{Items: items}}, mapErr(err)
}

func renderProfile(p content.Profile) content.Profile {
	p.BioHTML = markdown.Render(p.BioMD)
	return p
}

func renderProject(p content.Project) content.Project {
	p.BodyHTML, p.BuildHTML = markdown.Render(p.BodyMD), markdown.Render(p.BuildMD)
	return p
}

func renderPost(p content.Post) content.Post {
	p.BodyHTML = markdown.Render(p.BodyMD)
	return p
}

func renderExperience(items []content.Experience) []content.Experience {
	for i := range items {
		items[i].SummaryHTML = markdown.Render(items[i].SummaryMD)
	}
	return items
}

func (s *server) registerPublic(api huma.API) {
	tags := []string{"Public"}

	huma.Register(api, huma.Operation{
		OperationID: "get-profile", Method: http.MethodGet, Path: "/api/profile",
		Summary: "Get the profile", Tags: tags,
	}, func(ctx context.Context, _ *struct{}) (*ProfileOutput, error) {
		p, err := s.st.GetProfile(ctx)
		return &ProfileOutput{Body: renderProfile(p)}, mapErr(err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "list-projects", Method: http.MethodGet, Path: "/api/projects",
		Summary: "List published projects", Tags: tags,
	}, func(ctx context.Context, in *struct {
		Featured bool `query:"featured" doc:"Only featured projects"`
	}) (*bodyOut[List[content.Project]], error) {
		return list(s.st.ListProjects(ctx, store.Public, store.ProjectFilter{FeaturedOnly: in.Featured}))
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-project", Method: http.MethodGet, Path: "/api/projects/{slug}",
		Summary: "Get a published project", Tags: tags,
	}, func(ctx context.Context, in *SlugInput) (*bodyOut[content.Project], error) {
		p, err := s.st.GetProjectBySlug(ctx, store.Public, in.Slug)
		return &bodyOut[content.Project]{Body: renderProject(p)}, mapErr(err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "list-posts", Method: http.MethodGet, Path: "/api/posts",
		Summary: "List published posts", Tags: tags,
	}, func(ctx context.Context, in *struct {
		Tag         string `query:"tag" maxLength:"40"`
		Cornerstone bool   `query:"cornerstone" doc:"Only cornerstone posts"`
		Pinned      bool   `query:"pinned" doc:"Only posts pinned to the landing page"`
		Limit       int    `query:"limit" minimum:"0" maximum:"100" doc:"0 means all"`
	}) (*bodyOut[List[content.Post]], error) {
		return list(s.st.ListPosts(ctx, store.Public, store.PostFilter{
			Tag: in.Tag, Cornerstone: in.Cornerstone, Pinned: in.Pinned, Limit: in.Limit,
		}))
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-post", Method: http.MethodGet, Path: "/api/posts/{slug}",
		Summary: "Get a published post", Tags: tags,
	}, func(ctx context.Context, in *SlugInput) (*bodyOut[content.Post], error) {
		p, err := s.st.GetPostBySlug(ctx, store.Public, in.Slug)
		return &bodyOut[content.Post]{Body: renderPost(p)}, mapErr(err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "list-experience", Method: http.MethodGet, Path: "/api/experience",
		Summary: "List experience, current roles first", Tags: tags,
	}, func(ctx context.Context, _ *struct{}) (*bodyOut[List[content.Experience]], error) {
		items, err := s.st.ListExperience(ctx)
		return list(renderExperience(items), err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-build-info", Method: http.MethodGet, Path: "/api/build",
		Summary: "What this binary was built from", Tags: tags,
		Description: "Powers the colophon: the site reports the commit and toolchain it runs on.",
	}, func(context.Context, *struct{}) (*bodyOut[buildinfo.BuildInfo], error) {
		return &bodyOut[buildinfo.BuildInfo]{Body: buildinfo.Get()}, nil
	})
}

var mediaID = regexp.MustCompile(`^[a-f0-9]{64}$`)

// serveMedia streams an uploaded file. Ids are content hashes, so responses
// are immutable and cacheable forever. Documents are always downloads, under
// their cleaned name: a browser never renders one in the site's origin.
func (s *server) serveMedia(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mediaID.MatchString(id) || s.st == nil {
		http.NotFound(w, r)
		return
	}
	m, data, err := s.st.GetMedia(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", m.ContentType)
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	h.Set("ETag", `"`+id+`"`)
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("X-Content-Type-Options", "nosniff")
	if !strings.HasPrefix(m.ContentType, "image/") {
		name := m.Filename
		if name == "" {
			name = "attachment"
		}
		h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
}
