package api

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/DragonSecurity/dragonprincess/internal/attach"
	"github.com/DragonSecurity/dragonprincess/internal/content"
	"github.com/DragonSecurity/dragonprincess/internal/markdown"
	"github.com/DragonSecurity/dragonprincess/internal/store"
)

type (
	idInput struct {
		ID string `path:"id" maxLength:"64"`
	}
	createIn[I any] struct{ Body I }
	updateIn[I any] struct {
		ID   string `path:"id" maxLength:"64"`
		Body I
	}
)

// resource is one CMS collection; crud registers its five admin operations.
type resource[T, I any] struct {
	name, plural string
	list         func(context.Context) ([]T, error)
	get          func(context.Context, string) (T, error)
	create       func(context.Context, I) (T, error)
	update       func(context.Context, string, I) (T, error)
	del          func(context.Context, string) error
	render       func(T) T
}

func crud[T, I any](api huma.API, r resource[T, I]) {
	base, tags := "/api/admin/"+r.plural, []string{"Admin"}
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: path, Summary: summary,
			Tags: tags, Security: adminSecurity}
	}

	huma.Register(api, op("admin-list-"+r.plural, http.MethodGet, base, "List all "+r.plural+", drafts included"),
		func(ctx context.Context, _ *struct{}) (*bodyOut[List[T]], error) {
			return list(r.list(ctx))
		})
	huma.Register(api, op("admin-get-"+r.name, http.MethodGet, base+"/{id}", "Get a "+r.name),
		func(ctx context.Context, in *idInput) (*bodyOut[T], error) {
			v, err := r.get(ctx, in.ID)
			return &bodyOut[T]{Body: r.render(v)}, mapErr(err)
		})
	create := op("admin-create-"+r.name, http.MethodPost, base, "Create a "+r.name)
	create.DefaultStatus = http.StatusCreated
	huma.Register(api, create, func(ctx context.Context, in *createIn[I]) (*bodyOut[T], error) {
		v, err := r.create(ctx, in.Body)
		return &bodyOut[T]{Body: r.render(v)}, mapErr(err)
	})
	huma.Register(api, op("admin-update-"+r.name, http.MethodPut, base+"/{id}", "Replace a "+r.name),
		func(ctx context.Context, in *updateIn[I]) (*bodyOut[T], error) {
			v, err := r.update(ctx, in.ID, in.Body)
			return &bodyOut[T]{Body: r.render(v)}, mapErr(err)
		})
	del := op("admin-delete-"+r.name, http.MethodDelete, base+"/{id}", "Delete a "+r.name)
	del.DefaultStatus = http.StatusNoContent
	huma.Register(api, del, func(ctx context.Context, in *idInput) (*struct{}, error) {
		return nil, mapErr(r.del(ctx, in.ID))
	})
}

// Upload limits. Images are raster only: SVG is refused because it can carry
// script. Documents go through attach.Inspect, which refuses active content.
const (
	maxImage    = 8 << 20
	maxDocument = 32 << 20
)

var allowedImages = map[string]bool{
	"image/png": true, "image/jpeg": true, "image/webp": true, "image/gif": true,
}

type (
	PreviewRequest struct {
		Markdown string `json:"markdown" maxLength:"200000"`
	}
	PreviewResult struct {
		HTML string `json:"html"`
	}
)

type uploadForm struct {
	File huma.FormFile `form:"file" required:"true" doc:"A PNG, JPEG, WebP or GIF image up to 8 MiB, or a PDF, Word, Excel, PowerPoint or OpenDocument file up to 32 MiB"`
	Alt  string        `form:"alt" required:"false" maxLength:"300"`
}

func (s *server) registerAdmin(api huma.API) {
	tags := []string{"Admin"}
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: path, Summary: summary,
			Tags: tags, Security: adminSecurity}
	}
	st := s.st
	if st == nil { // spec generation: handlers are registered, never called
		st = &store.Store{}
	}

	huma.Register(api, op("admin-update-profile", http.MethodPut, "/api/admin/profile", "Replace the profile"),
		func(ctx context.Context, in *createIn[content.ProfileInput]) (*ProfileOutput, error) {
			p, err := st.PutProfile(ctx, in.Body)
			return &ProfileOutput{Body: renderProfile(p)}, mapErr(err)
		})

	crud(api, resource[content.Project, content.ProjectInput]{
		name: "project", plural: "projects",
		list: func(ctx context.Context) ([]content.Project, error) {
			return st.ListProjects(ctx, store.Admin, store.ProjectFilter{})
		},
		get: st.GetProject, create: st.CreateProject, update: st.UpdateProject, del: st.DeleteProject,
		render: renderProject,
	})
	crud(api, resource[content.Post, content.PostInput]{
		name: "post", plural: "posts",
		list: func(ctx context.Context) ([]content.Post, error) {
			return st.ListPosts(ctx, store.Admin, store.PostFilter{})
		},
		get: st.GetPost, create: st.CreatePost, update: st.UpdatePost, del: st.DeletePost,
		render: renderPost,
	})
	crud(api, resource[content.Experience, content.ExperienceInput]{
		name: "experience", plural: "experience",
		list: st.ListExperience, get: st.GetExperience, create: st.CreateExperience,
		update: st.UpdateExperience, del: st.DeleteExperience,
		render: func(e content.Experience) content.Experience { return renderExperience([]content.Experience{e})[0] },
	})

	// --- media ---
	huma.Register(api, op("admin-list-media", http.MethodGet, "/api/admin/media", "List uploaded images and documents"),
		func(ctx context.Context, _ *struct{}) (*bodyOut[List[content.Media]], error) {
			return list(st.ListMedia(ctx))
		})
	upload := op("admin-upload-media", http.MethodPost, "/api/admin/media", "Upload an image or document")
	upload.MaxBodyBytes = maxDocument + 64<<10
	upload.DefaultStatus = http.StatusCreated
	huma.Register(api, upload, func(ctx context.Context, in *struct {
		RawBody huma.MultipartFormFiles[uploadForm]
	}) (*bodyOut[content.Media], error) {
		form := in.RawBody.Data()
		data, err := io.ReadAll(io.LimitReader(form.File, maxDocument+1))
		if err != nil {
			return nil, huma.Error400BadRequest("could not read upload")
		}
		if len(data) > maxDocument {
			return nil, huma.Error413RequestEntityTooLarge("file larger than 32 MiB")
		}
		// Trust the bytes, never the client's file name or declared type.
		ct, filename := http.DetectContentType(data), ""
		switch {
		case allowedImages[ct]:
			if len(data) > maxImage {
				return nil, huma.Error413RequestEntityTooLarge("image larger than 8 MiB")
			}
		default:
			kind, err := attach.Inspect(data)
			var rej *attach.Rejection
			if errors.As(err, &rej) {
				return nil, huma.Error415UnsupportedMediaType("not accepted: " + rej.Reason)
			}
			if err != nil {
				return nil, mapErr(err)
			}
			ct, filename = kind.ContentType, attach.CleanName(form.File.Filename, kind)
		}
		m, err := st.PutMedia(ctx, ct, form.Alt, filename, data)
		return &bodyOut[content.Media]{Body: m}, mapErr(err)
	})
	delMedia := op("admin-delete-media", http.MethodDelete, "/api/admin/media/{id}", "Delete an image")
	delMedia.DefaultStatus = http.StatusNoContent
	huma.Register(api, delMedia, func(ctx context.Context, in *idInput) (*struct{}, error) {
		return nil, mapErr(st.DeleteMedia(ctx, in.ID))
	})

	// --- editor helpers ---
	huma.Register(api, op("admin-preview-markdown", http.MethodPost, "/api/admin/preview",
		"Render markdown exactly as the public site will"),
		func(_ context.Context, in *createIn[PreviewRequest]) (*bodyOut[PreviewResult], error) {
			return &bodyOut[PreviewResult]{Body: PreviewResult{HTML: markdown.Render(in.Body.Markdown)}}, nil
		})

	// --- passkeys ---
	huma.Register(api, op("admin-list-passkeys", http.MethodGet, "/api/admin/passkeys", "List passkeys"),
		func(ctx context.Context, _ *struct{}) (*bodyOut[List[store.Passkey]], error) {
			return list(st.ListCredentials(ctx))
		})
	delKey := op("admin-delete-passkey", http.MethodDelete, "/api/admin/passkeys/{id}", "Remove a passkey")
	delKey.DefaultStatus = http.StatusNoContent
	delKey.Description = "Refuses to remove the last passkey, so the owner cannot lock themselves out."
	huma.Register(api, delKey, func(ctx context.Context, in *idInput) (*struct{}, error) {
		return nil, mapErr(st.DeleteCredential(ctx, in.ID))
	})
}
