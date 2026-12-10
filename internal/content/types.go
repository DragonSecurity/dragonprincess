// Package content defines the CMS content model. These types are the contract:
// Huma derives the OpenAPI schema from their tags, the TypeScript SDK is
// generated from that schema, and the store persists them. Change a field here
// and `just sdk` carries it all the way to the React UI's types.
package content

import "time"

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
)

// Validation lives in the struct tags below (slugs, http(s)-only URLs so a
// stored link can never become a javascript: URL, YYYY-MM dates, sha256 media
// ids). Huma enforces them on every request and publishes them in the schema.

type Link struct {
	Label string `json:"label" minLength:"1" maxLength:"60" example:"GitHub"`
	URL   string `json:"url" minLength:"1" maxLength:"500" pattern:"^(https?://|mailto:)[^\\s]+$" example:"https://github.com/DragonSecurity"`
}

type SkillGroup struct {
	Name  string   `json:"name" minLength:"1" maxLength:"60" example:"Backend"`
	Items []string `json:"items" nullable:"false" maxItems:"50"`
}

type Profile struct {
	Name          string       `json:"name"`
	Headline      string       `json:"headline"`
	Location      string       `json:"location"`
	Availability  string       `json:"availability" doc:"Short status line, e.g. 'Open to staff/principal roles'"`
	BioMD         string       `json:"bioMd"`
	BioHTML       string       `json:"bioHtml" readOnly:"true" doc:"Sanitized HTML rendered from bioMd"`
	AvatarMediaID *string      `json:"avatarMediaId,omitempty"`
	Links         []Link       `json:"links" nullable:"false"`
	Skills        []SkillGroup `json:"skills" nullable:"false"`
	UpdatedAt     time.Time    `json:"updatedAt"`
}

type ProfileInput struct {
	Name          string       `json:"name" maxLength:"100"`
	Headline      string       `json:"headline" maxLength:"200"`
	Location      string       `json:"location" maxLength:"100"`
	Availability  string       `json:"availability" maxLength:"120"`
	BioMD         string       `json:"bioMd" maxLength:"20000"`
	AvatarMediaID *string      `json:"avatarMediaId,omitempty" pattern:"^[a-f0-9]{64}$"`
	Links         []Link       `json:"links,omitempty" maxItems:"20"`
	Skills        []SkillGroup `json:"skills,omitempty" maxItems:"20"`
}

type Project struct {
	ID           string     `json:"id"`
	Slug         string     `json:"slug"`
	Title        string     `json:"title"`
	Summary      string     `json:"summary"`
	BodyMD       string     `json:"bodyMd"`
	BodyHTML     string     `json:"bodyHtml,omitempty" readOnly:"true" doc:"Rendered on detail endpoints only"`
	BuildMD      string     `json:"buildMd" doc:"The 'how I built it' write-up"`
	BuildHTML    string     `json:"buildHtml,omitempty" readOnly:"true"`
	Stack        []string   `json:"stack" nullable:"false"`
	RepoURL      string     `json:"repoUrl"`
	LiveURL      string     `json:"liveUrl"`
	CoverMediaID *string    `json:"coverMediaId,omitempty"`
	Featured     bool       `json:"featured"`
	SortOrder    int        `json:"sortOrder"`
	Status       Status     `json:"status" enum:"draft,published"`
	PublishedAt  *time.Time `json:"publishedAt,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

type ProjectInput struct {
	Slug         string     `json:"slug" minLength:"1" maxLength:"80" pattern:"^[a-z0-9]+(?:-[a-z0-9]+)*$"`
	Title        string     `json:"title" minLength:"1" maxLength:"140"`
	Summary      string     `json:"summary" maxLength:"400"`
	BodyMD       string     `json:"bodyMd" maxLength:"200000"`
	BuildMD      string     `json:"buildMd" maxLength:"200000"`
	Stack        []string   `json:"stack,omitempty" maxItems:"30"`
	RepoURL      string     `json:"repoUrl" maxLength:"500" pattern:"^(https?://[^\\s]+)?$"`
	LiveURL      string     `json:"liveUrl" maxLength:"500" pattern:"^(https?://[^\\s]+)?$"`
	CoverMediaID *string    `json:"coverMediaId,omitempty" pattern:"^[a-f0-9]{64}$"`
	Featured     bool       `json:"featured"`
	SortOrder    int        `json:"sortOrder"`
	Status       Status     `json:"status" enum:"draft,published"`
	PublishedAt  *time.Time `json:"publishedAt,omitempty" doc:"Defaults to now on first publish. A future time schedules it."`
}

type Post struct {
	ID             string     `json:"id"`
	Slug           string     `json:"slug"`
	Title          string     `json:"title"`
	Summary        string     `json:"summary"`
	BodyMD         string     `json:"bodyMd"`
	BodyHTML       string     `json:"bodyHtml,omitempty" readOnly:"true"`
	Tags           []string   `json:"tags" nullable:"false"`
	CoverMediaID   *string    `json:"coverMediaId,omitempty"`
	Cornerstone    bool       `json:"cornerstone" doc:"A foundational piece, listed first on /writing"`
	Pinned         bool       `json:"pinned" doc:"Shown on the landing page; only a cornerstone post can be pinned"`
	ReadingMinutes int        `json:"readingMinutes" readOnly:"true"`
	Status         Status     `json:"status" enum:"draft,published"`
	PublishedAt    *time.Time `json:"publishedAt,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

type PostInput struct {
	Slug         string     `json:"slug" minLength:"1" maxLength:"80" pattern:"^[a-z0-9]+(?:-[a-z0-9]+)*$"`
	Title        string     `json:"title" minLength:"1" maxLength:"140"`
	Summary      string     `json:"summary" maxLength:"400"`
	BodyMD       string     `json:"bodyMd" maxLength:"200000"`
	Tags         []string   `json:"tags,omitempty" maxItems:"12"`
	CoverMediaID *string    `json:"coverMediaId,omitempty" pattern:"^[a-f0-9]{64}$"`
	Cornerstone  bool       `json:"cornerstone,omitempty"`
	Pinned       bool       `json:"pinned,omitempty" doc:"Requires cornerstone"`
	Status       Status     `json:"status" enum:"draft,published"`
	PublishedAt  *time.Time `json:"publishedAt,omitempty"`
}

type Experience struct {
	ID           string    `json:"id"`
	Organization string    `json:"organization"`
	Role         string    `json:"role"`
	Location     string    `json:"location"`
	URL          string    `json:"url"`
	StartDate    string    `json:"startDate" doc:"YYYY-MM"`
	EndDate      *string   `json:"endDate,omitempty" doc:"YYYY-MM; absent means current"`
	SummaryMD    string    `json:"summaryMd"`
	SummaryHTML  string    `json:"summaryHtml" readOnly:"true"`
	Highlights   []string  `json:"highlights" nullable:"false"`
	Stack        []string  `json:"stack" nullable:"false"`
	SortOrder    int       `json:"sortOrder"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type ExperienceInput struct {
	Organization string   `json:"organization" minLength:"1" maxLength:"140"`
	Role         string   `json:"role" minLength:"1" maxLength:"140"`
	Location     string   `json:"location" maxLength:"100"`
	URL          string   `json:"url" maxLength:"500" pattern:"^(https?://[^\\s]+)?$"`
	StartDate    string   `json:"startDate" pattern:"^\\d{4}-(0[1-9]|1[0-2])$"`
	EndDate      *string  `json:"endDate,omitempty" pattern:"^\\d{4}-(0[1-9]|1[0-2])$"`
	SummaryMD    string   `json:"summaryMd" maxLength:"20000"`
	Highlights   []string `json:"highlights,omitempty" maxItems:"20"`
	Stack        []string `json:"stack,omitempty" maxItems:"30"`
	SortOrder    int      `json:"sortOrder"`
}

type Media struct {
	ID          string    `json:"id" doc:"sha256 of the bytes; also the URL: /media/{id}"`
	ContentType string    `json:"contentType"`
	Filename    string    `json:"filename" doc:"Download name for documents; empty for images"`
	Size        int64     `json:"size"`
	Alt         string    `json:"alt"`
	CreatedAt   time.Time `json:"createdAt"`
}
