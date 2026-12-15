# Themes

A theme renders the public site in Go. Set `DP_THEME` to a folder name here to
use it; leave it empty and React renders those pages as before. The admin is
always React, with its own colours in `ui/src/styles/app.css`.

With `just dev`, themes are read from this folder and open pages reload when
you save. Production uses the copy embedded in the binary.

```
themes/<name>/
  theme.yaml            name (same as the folder), version, settings
  templates/
    base.html           defines "base", the whole document; prints {{.Head}}
    home.html           each page defines "main"
    projects.html
    project.html
    writing.html
    post.html
    cv.html
    colophon.html
    error.html          404 and 500, see {{.Status}} and {{.Section}}
    partials/*.html     optional, shared by every page
  assets/               served at /theme/<name>/
```

Templates are Go [`html/template`](https://pkg.go.dev/html/template). A theme
that is incomplete or does not parse stops the server from starting.

## What a page gets

| Field | On | |
| --- | --- | --- |
| `.Head` | all | Title and SEO tags. Print it inside `<head>` |
| `.Section` | all | First path segment, for the current nav item |
| `.Site` | all | `Name`, `Year`, `Commit` |
| `.Status` | all | HTTP status |
| `.Home` | home | `Profile`, `Bio`, `Current` role, `Pinned`, `Recent`, `Projects` |
| `.Projects` | projects | `Projects` |
| `.Project` | project | `Slug`, `Title`, `Summary`, `Published`, `CoverURL`, `LiveURL`, `RepoURL`, `Stack`, `Body`, `Build` |
| `.CV` | cv | `Profile`, `Roles` (`Start`, `End`, `Current`, `Summary`, `Highlights`, ...) |
| `.Colophon` | colophon | `Build` (version, commit, modules, provenance), `Committed` |
| `.Writing` | writing | `Tag` (when filtering), `Cornerstone`, `Posts` (the rest) |
| `.Post` | post | `Slug`, `Title`, `Summary`, `Published`, `ReadingMinutes`, `Cornerstone`, `CoverURL`, `Tags`, `Body` |

The exact types are at the top of `internal/web/site.go`.

| Function | |
| --- | --- |
| `asset "css/theme.css"` | URL of a file in `assets/`, versioned for caching |
| `setting "key"` | A setting from `theme.yaml` (its default, for now) |
| `date`, `isodate` | `4 March 2026`, and the form `<time datetime>` wants. UTC |
| `month` | `Mar 2026` |
| `join` | A list as `a, b, c` |

## Rules

- Link posts as `/writing/{{.Slug}}`, projects as `/projects/{{.Slug}}` and tags as `/writing?tag={{.}}`. Go escapes
  each value for where it lands, and the fixed prefix keeps the link on-site.
- Scripts go in `assets/`. The Content-Security-Policy blocks inline ones.
- Templates only ever receive published content.
- The tests in `internal/api/theme_test.go` run against every theme here.
