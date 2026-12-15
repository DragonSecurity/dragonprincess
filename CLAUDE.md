# CLAUDE.md

Portfolio for dragonprincess.info: Go + Huma CMS, SQLite, embedded React UI on a
generated SDK. See README.md for the architecture.

## Rules

- **The Go types are the contract.** Change content fields in
  `internal/content/types.go`, then run `just sdk`. Never hand-edit
  `docs/openapi.json` or `ui/src/sdk/`; CI fails on drift.
- **Schema names become TS type names.** Give request/response bodies named
  types (or `List[T]` / `bodyOut[T]`). Anonymous structs produce names like
  `Admin-foo-barRequest`.
- **Output slices** carry `nullable:"false"` (the store always returns `[]`);
  **input slices** use `omitempty`.
- **Admin auth is declared, not checked by hand.** Add `Security: adminSecurity`
  to the operation; `requireSession` enforces it and the spec documents it.
- **Public reads go through `store.Public`**, which filters on status *and*
  `published_at <= now`. Don't write a public query that bypasses it.
- **Long-form posts** can live as markdown in `content/` and load as drafts with
  `just import content/omada/*.md` (`--update` replaces existing slugs).
  Callouts use GitHub alert syntax (`> [!TIP]`); `- [ ]` renders a checklist.
- **Cornerstone posts** head /writing under "Start here"; a cornerstone post can
  also be pinned to the landing page. A pin without the cornerstone flag is
  refused by the store (422) and by a CHECK in the schema. `posts import
  --update` keeps both flags.
- **Uploads trust bytes, never names.** Images are sniffed against a raster
  allowlist; documents (PDF, docx/xlsx/pptx, odt/ods/odp) go through
  `internal/attach.Inspect`, which refuses macros, scripts, ActiveX, OLE
  packages, external relationships, DDE and PDF actions. Documents are always
  served as `attachment` downloads. Add a type there, with tests that attack it.
- **Migrations** are embedded goose SQL files in `internal/store/migrations`.
  Add a new numbered file; never edit an applied one.
- **UI uses Yarn 4** (`ui/`, node-modules linker). TypeScript stays on 6.x:
  Hey API needs the JS compiler API, which TS 7 doesn't ship.
- **Admin links are absolute** (`/admin/...`). `Admin` mounts at `admin/*`, and
  relative paths in a splat route resolve against the full URL, so they nest.
- **Themes** (`themes/<name>/`, chosen by `DP_THEME`) render every public page in
  Go; see `themes/README.md`. Templates get view data from
  `internal/web/site.go`, never the store. Only `markdown.Render` or `headTmpl`
  output may become `template.HTML`. Links from the admin to public pages need
  `reloadDocument`, or they bypass the theme.
- Design tokens live in the theme's `assets/css/theme.css` for the public site and
  in `ui/src/styles/app.css` for the admin (and the React pages used without a
  theme). Brass is for structure only,
  lilac for interaction only, ember for errors.

## Commands

```sh
just dev        # go (proxy mode) + vite; open :8080
just sdk        # spec + TS SDK
just check      # vet, race tests, typecheck, lint, SDK drift
just build      # UI + single binary
```
