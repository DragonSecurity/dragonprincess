package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"uuid"

	"github.com/DragonSecurity/dragonprincess/internal/content"
)

// Visibility selects which rows a query may return. Public callers only ever
// see published rows whose publish time has passed; drafts and scheduled
// items exist only for the admin.
type Visibility int

const (
	Public Visibility = iota
	Admin
)

func (s *Store) publicClause(v Visibility) (string, []any) {
	if v == Admin {
		return "1=1", nil
	}
	return "status = 'published' AND published_at <= ?", []any{fmtTime(s.now())}
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func newID() string { return uuid.NewV7().String() }

// publishedAt decides the stored publish time: keep an explicit one, keep the
// existing one on re-save, and stamp now on first publish.
func (s *Store) publishedAt(status content.Status, requested, existing *time.Time) *time.Time {
	switch {
	case requested != nil:
		return requested
	case existing != nil:
		return existing
	case status == content.StatusPublished:
		t := s.now()
		return &t
	}
	return nil
}

// --- profile ---------------------------------------------------------------

func (s *Store) GetProfile(ctx context.Context) (content.Profile, error) {
	var (
		p                  content.Profile
		avatar             sql.NullString
		links, skills, upd string
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT name, headline, location, availability, bio_md, avatar_media_id, links, skills, updated_at
		FROM profile WHERE id = 1`).
		Scan(&p.Name, &p.Headline, &p.Location, &p.Availability, &p.BioMD, &avatar, &links, &skills, &upd)
	if errors.Is(err, sql.ErrNoRows) {
		return content.Profile{Links: []content.Link{}, Skills: []content.SkillGroup{}}, nil
	}
	if err != nil {
		return p, err
	}
	p.AvatarMediaID = strPtr(avatar)
	p.Links = fromJSON[[]content.Link](links)
	p.Skills = fromJSON[[]content.SkillGroup](skills)
	p.UpdatedAt = parseTime(upd)
	return p, nil
}

func (s *Store) PutProfile(ctx context.Context, in content.ProfileInput) (content.Profile, error) {
	if err := s.requireImage(ctx, in.AvatarMediaID); err != nil {
		return content.Profile{}, err
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO profile (id, name, headline, location, availability, bio_md, avatar_media_id, links, skills, updated_at)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			name = excluded.name, headline = excluded.headline, location = excluded.location,
			availability = excluded.availability, bio_md = excluded.bio_md,
			avatar_media_id = excluded.avatar_media_id, links = excluded.links,
			skills = excluded.skills, updated_at = excluded.updated_at`,
		in.Name, in.Headline, in.Location, in.Availability, in.BioMD, nullStr(in.AvatarMediaID),
		toJSON(orEmpty(in.Links)), toJSON(orEmpty(in.Skills)), fmtTime(s.now()))
	if err != nil {
		return content.Profile{}, mapFK(err)
	}
	return s.GetProfile(ctx)
}

// --- projects --------------------------------------------------------------

const projectCols = `id, slug, title, summary, body_md, build_md, stack, repo_url, live_url,
	cover_media_id, featured, sort_order, status, published_at, created_at, updated_at`

func scanProject(row interface{ Scan(...any) error }) (content.Project, error) {
	var (
		p                content.Project
		stack, cr, up    string
		cover, published sql.NullString
	)
	err := row.Scan(&p.ID, &p.Slug, &p.Title, &p.Summary, &p.BodyMD, &p.BuildMD, &stack, &p.RepoURL,
		&p.LiveURL, &cover, &p.Featured, &p.SortOrder, &p.Status, &published, &cr, &up)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	p.Stack = fromJSON[[]string](stack)
	p.CoverMediaID = strPtr(cover)
	p.PublishedAt = parseTimePtr(published)
	p.CreatedAt, p.UpdatedAt = parseTime(cr), parseTime(up)
	return p, err
}

type ProjectFilter struct {
	FeaturedOnly bool
}

func (s *Store) ListProjects(ctx context.Context, v Visibility, f ProjectFilter) ([]content.Project, error) {
	where, args := s.publicClause(v)
	if f.FeaturedOnly {
		where += " AND featured = 1"
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+projectCols+` FROM projects WHERE `+where+`
		ORDER BY featured DESC, sort_order ASC, COALESCE(published_at, created_at) DESC`, args...)
	if err != nil {
		return nil, err
	}
	return collect(rows, scanProject)
}

func (s *Store) GetProjectBySlug(ctx context.Context, v Visibility, slug string) (content.Project, error) {
	where, args := s.publicClause(v)
	return scanProject(s.db.QueryRowContext(ctx,
		`SELECT `+projectCols+` FROM projects WHERE slug = ? AND `+where, append([]any{slug}, args...)...))
}

func (s *Store) GetProject(ctx context.Context, id string) (content.Project, error) {
	return scanProject(s.db.QueryRowContext(ctx, `SELECT `+projectCols+` FROM projects WHERE id = ?`, id))
}

func (s *Store) CreateProject(ctx context.Context, in content.ProjectInput) (content.Project, error) {
	if err := s.requireImage(ctx, in.CoverMediaID); err != nil {
		return content.Project{}, err
	}
	id, now := newID(), fmtTime(s.now())
	_, err := s.db.ExecContext(ctx, `INSERT INTO projects (`+projectCols+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, in.Slug, in.Title, in.Summary, in.BodyMD, in.BuildMD, toJSON(orEmpty(in.Stack)), in.RepoURL,
		in.LiveURL, nullStr(in.CoverMediaID), in.Featured, in.SortOrder, in.Status,
		fmtTimePtr(s.publishedAt(in.Status, in.PublishedAt, nil)), now, now)
	if err != nil {
		return content.Project{}, mapWriteErr(err)
	}
	return s.GetProject(ctx, id)
}

func (s *Store) UpdateProject(ctx context.Context, id string, in content.ProjectInput) (content.Project, error) {
	if err := s.requireImage(ctx, in.CoverMediaID); err != nil {
		return content.Project{}, err
	}
	cur, err := s.GetProject(ctx, id)
	if err != nil {
		return cur, err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE projects SET slug = ?, title = ?, summary = ?, body_md = ?,
		build_md = ?, stack = ?, repo_url = ?, live_url = ?, cover_media_id = ?, featured = ?,
		sort_order = ?, status = ?, published_at = ?, updated_at = ? WHERE id = ?`,
		in.Slug, in.Title, in.Summary, in.BodyMD, in.BuildMD, toJSON(orEmpty(in.Stack)), in.RepoURL,
		in.LiveURL, nullStr(in.CoverMediaID), in.Featured, in.SortOrder, in.Status,
		fmtTimePtr(s.publishedAt(in.Status, in.PublishedAt, cur.PublishedAt)), fmtTime(s.now()), id)
	if err != nil {
		return content.Project{}, mapWriteErr(err)
	}
	return s.GetProject(ctx, id)
}

func (s *Store) DeleteProject(ctx context.Context, id string) error {
	return s.deleteByID(ctx, "projects", id)
}

// --- posts -----------------------------------------------------------------

const postCols = `id, slug, title, summary, body_md, tags, cover_media_id, cornerstone, pinned,
	status, published_at, created_at, updated_at`

func scanPost(row interface{ Scan(...any) error }) (content.Post, error) {
	var (
		p                content.Post
		tags, cr, up     string
		cover, published sql.NullString
	)
	err := row.Scan(&p.ID, &p.Slug, &p.Title, &p.Summary, &p.BodyMD, &tags, &cover,
		&p.Cornerstone, &p.Pinned, &p.Status, &published, &cr, &up)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	p.Tags = fromJSON[[]string](tags)
	p.CoverMediaID = strPtr(cover)
	p.PublishedAt = parseTimePtr(published)
	p.CreatedAt, p.UpdatedAt = parseTime(cr), parseTime(up)
	p.ReadingMinutes = max(1, (len(strings.Fields(p.BodyMD))+199)/200)
	return p, err
}

type PostFilter struct {
	Tag         string
	Cornerstone bool // only cornerstone posts (pinned ones included)
	Pinned      bool // only posts pinned to the landing page
	Limit       int
}

func (s *Store) ListPosts(ctx context.Context, v Visibility, f PostFilter) ([]content.Post, error) {
	where, args := s.publicClause(v)
	if f.Tag != "" {
		where += " AND EXISTS (SELECT 1 FROM json_each(posts.tags) WHERE value = ?)"
		args = append(args, f.Tag)
	}
	if f.Cornerstone {
		where += " AND cornerstone = 1"
	}
	if f.Pinned {
		where += " AND pinned = 1"
	}
	q := `SELECT ` + postCols + ` FROM posts WHERE ` + where +
		` ORDER BY COALESCE(published_at, created_at) DESC`
	if f.Limit > 0 {
		q += " LIMIT ?"
		args = append(args, f.Limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return collect(rows, scanPost)
}

func (s *Store) GetPostBySlug(ctx context.Context, v Visibility, slug string) (content.Post, error) {
	where, args := s.publicClause(v)
	return scanPost(s.db.QueryRowContext(ctx,
		`SELECT `+postCols+` FROM posts WHERE slug = ? AND `+where, append([]any{slug}, args...)...))
}

func (s *Store) GetPost(ctx context.Context, id string) (content.Post, error) {
	return scanPost(s.db.QueryRowContext(ctx, `SELECT `+postCols+` FROM posts WHERE id = ?`, id))
}

// ErrPinNeedsCornerstone is returned when a post is pinned without being a
// cornerstone post. The schema's CHECK enforces the same rule.
var ErrPinNeedsCornerstone = errors.New("only a cornerstone post can be pinned to the landing page")

func (s *Store) CreatePost(ctx context.Context, in content.PostInput) (content.Post, error) {
	if in.Pinned && !in.Cornerstone {
		return content.Post{}, ErrPinNeedsCornerstone
	}
	if err := s.requireImage(ctx, in.CoverMediaID); err != nil {
		return content.Post{}, err
	}
	id, now := newID(), fmtTime(s.now())
	_, err := s.db.ExecContext(ctx, `INSERT INTO posts (`+postCols+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, in.Slug, in.Title, in.Summary, in.BodyMD, toJSON(orEmpty(in.Tags)), nullStr(in.CoverMediaID),
		in.Cornerstone, in.Pinned, in.Status, fmtTimePtr(s.publishedAt(in.Status, in.PublishedAt, nil)), now, now)
	if err != nil {
		return content.Post{}, mapWriteErr(err)
	}
	return s.GetPost(ctx, id)
}

func (s *Store) UpdatePost(ctx context.Context, id string, in content.PostInput) (content.Post, error) {
	if in.Pinned && !in.Cornerstone {
		return content.Post{}, ErrPinNeedsCornerstone
	}
	if err := s.requireImage(ctx, in.CoverMediaID); err != nil {
		return content.Post{}, err
	}
	cur, err := s.GetPost(ctx, id)
	if err != nil {
		return cur, err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE posts SET slug = ?, title = ?, summary = ?, body_md = ?,
		tags = ?, cover_media_id = ?, cornerstone = ?, pinned = ?, status = ?, published_at = ?,
		updated_at = ? WHERE id = ?`,
		in.Slug, in.Title, in.Summary, in.BodyMD, toJSON(orEmpty(in.Tags)), nullStr(in.CoverMediaID),
		in.Cornerstone, in.Pinned, in.Status, fmtTimePtr(s.publishedAt(in.Status, in.PublishedAt, cur.PublishedAt)),
		fmtTime(s.now()), id)
	if err != nil {
		return content.Post{}, mapWriteErr(err)
	}
	return s.GetPost(ctx, id)
}

func (s *Store) DeletePost(ctx context.Context, id string) error {
	return s.deleteByID(ctx, "posts", id)
}

// --- experience ------------------------------------------------------------

const experienceCols = `id, organization, role, location, url, start_date, end_date, summary_md,
	highlights, stack, sort_order, created_at, updated_at`

func scanExperience(row interface{ Scan(...any) error }) (content.Experience, error) {
	var (
		e                 content.Experience
		hl, stack, cr, up string
		end               sql.NullString
	)
	err := row.Scan(&e.ID, &e.Organization, &e.Role, &e.Location, &e.URL, &e.StartDate, &end,
		&e.SummaryMD, &hl, &stack, &e.SortOrder, &cr, &up)
	if errors.Is(err, sql.ErrNoRows) {
		return e, ErrNotFound
	}
	e.EndDate = strPtr(end)
	e.Highlights = fromJSON[[]string](hl)
	e.Stack = fromJSON[[]string](stack)
	e.CreatedAt, e.UpdatedAt = parseTime(cr), parseTime(up)
	return e, err
}

func (s *Store) ListExperience(ctx context.Context) ([]content.Experience, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+experienceCols+` FROM experience
		ORDER BY end_date IS NOT NULL, start_date DESC, sort_order ASC`)
	if err != nil {
		return nil, err
	}
	return collect(rows, scanExperience)
}

func (s *Store) GetExperience(ctx context.Context, id string) (content.Experience, error) {
	return scanExperience(s.db.QueryRowContext(ctx,
		`SELECT `+experienceCols+` FROM experience WHERE id = ?`, id))
}

func (s *Store) CreateExperience(ctx context.Context, in content.ExperienceInput) (content.Experience, error) {
	id, now := newID(), fmtTime(s.now())
	_, err := s.db.ExecContext(ctx, `INSERT INTO experience (`+experienceCols+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, in.Organization, in.Role, in.Location, in.URL, in.StartDate, nullStr(in.EndDate),
		in.SummaryMD, toJSON(orEmpty(in.Highlights)), toJSON(orEmpty(in.Stack)), in.SortOrder, now, now)
	if err != nil {
		return content.Experience{}, mapWriteErr(err)
	}
	return s.GetExperience(ctx, id)
}

func (s *Store) UpdateExperience(ctx context.Context, id string, in content.ExperienceInput) (content.Experience, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE experience SET organization = ?, role = ?, location = ?,
		url = ?, start_date = ?, end_date = ?, summary_md = ?, highlights = ?, stack = ?,
		sort_order = ?, updated_at = ? WHERE id = ?`,
		in.Organization, in.Role, in.Location, in.URL, in.StartDate, nullStr(in.EndDate), in.SummaryMD,
		toJSON(orEmpty(in.Highlights)), toJSON(orEmpty(in.Stack)), in.SortOrder, fmtTime(s.now()), id)
	if err != nil {
		return content.Experience{}, mapWriteErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return content.Experience{}, ErrNotFound
	}
	return s.GetExperience(ctx, id)
}

func (s *Store) DeleteExperience(ctx context.Context, id string) error {
	return s.deleteByID(ctx, "experience", id)
}

// --- shared ----------------------------------------------------------------

// deleteByID is only ever called with a table name from this file.
func (s *Store) deleteByID(ctx context.Context, table, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM `+table+` WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func collect[T any](rows *sql.Rows, scan func(interface{ Scan(...any) error }) (T, error)) ([]T, error) {
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// ErrBadReference is returned when an input points at media that does not exist.
var ErrBadReference = errors.New("referenced media does not exist")

func mapFK(err error) error {
	if err != nil && strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
		return ErrBadReference
	}
	return err
}

func mapWriteErr(err error) error {
	if isUnique(err) {
		return ErrConflict
	}
	return mapFK(err)
}
