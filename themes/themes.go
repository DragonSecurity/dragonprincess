// Package themes embeds the site's themes. Each folder is one theme; see
// README.md here for what goes in it.
package themes

import "embed"

// FS holds every theme, as <name>/theme.yaml, <name>/templates and
// <name>/assets. A new folder with those three is picked up by the next build.
//
//go:embed */theme.yaml */templates */assets
var FS embed.FS
