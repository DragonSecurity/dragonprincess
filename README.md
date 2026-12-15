# dragonprincess.info

My portfolio, and a working example of how I build: a **Huma** headless CMS
with **SQLite**, and a **React + TypeScript** UI that talks to it only through an
SDK **generated from the API's own OpenAPI 3.1 document**. It all ships as one
Go binary.

```
Go structs ─▶ Huma operations ─▶ docs/openapi.json ─▶ Hey API SDK ─▶ React UI ─▶ go:embed ─▶ one binary
  (tags =        (validated,        (committed,          (ui/src/sdk,     (public site      (+ SQLite file
  validation)    documented)        diffed in CI)        never edited)    + CMS admin)       = whole site)
```

## What's in it

- **Content**: profile, projects (with a "how I built it" section), writing,
  and experience/CV. Markdown is rendered and sanitized server-side
  (goldmark + bluemonday), with syntax highlighting.
- **SEO without SSR**: Go injects per-route `<title>`, description, Open Graph
  and JSON-LD into the SPA shell from CMS data, and serves `sitemap.xml`,
  `rss.xml` and `robots.txt`. Unknown routes and unpublished content return
  real 404s.
- **Themes**: with `DP_THEME` set, Go renders the home, writing list and post
  pages from a folder in `themes/`, and those pages need no JavaScript. React
  serves the rest. See `themes/README.md`.
- **Passkey-only admin** for a single owner, with no passwords. The first passkey is
  enrolled with a one-time link from `dragonprincess owner enroll`, which
  needs shell access to the server. Sessions are HttpOnly SameSite=Strict
  cookies, stored only as hashes. Every state-changing request must come from
  the site's own Origin.
- **Drafts and scheduling**: public queries filter on status *and* publish
  time inside the store, so drafts can't leak through the API, sitemap or RSS.
  Tests pin this down.
- **Images** are stored in SQLite (content-addressed, served immutable). Uploads
  are type-sniffed, and SVG is refused.
- **Single-file backups**: `dragonprincess backup` (`VACUUM INTO`) or
  Litestream for continuous replication (`deploy/`).
- **Colophon page** shows the commit and dependency versions the binary was
  built from.

## Develop

Requires Go 1.27+, Node 26 (see `ui/.nvmrc`) with Yarn 4 via Corepack (`npm i -g corepack` on Node 25+), and optionally `just` and `mprocs`.

```sh
cp .env.example .env
(cd ui && yarn install)
just seed          # placeholder content in ./data
just dev           # Go on :8080 proxying to Vite on :5173
just enroll        # prints a link that registers your passkey
```

Open **http://localhost:8080** (not :5173). The Go server proxies the UI in dev,
so the API, the cookie and WebAuthn all share one origin.

After changing anything in `internal/content` or `internal/api`:

```sh
just sdk           # rewrites docs/openapi.json and ui/src/sdk
```

The TypeScript build fails until the UI matches. API docs are at `/api/docs`.

| Command | What it does |
| --- | --- |
| `dragonprincess serve` | Serve site, API and admin |
| `dragonprincess owner enroll` | One-time passkey registration link (15 min) |
| `dragonprincess owner reset --yes` | Remove all passkeys and sessions (recovery) |
| `dragonprincess backup <file>` | Consistent snapshot while running |
| `dragonprincess generate spec\|sdk\|chroma-css` | Code generation |
| `dragonprincess seed` | Placeholder content (empty DB only) |

## Deploy

Releases are built by CI: push a `vX.Y.Z` tag and `.github/workflows/release.yml`
builds the image, pushes it to GHCR and attaches a signed build provenance
attestation. Release builds show a "Signed build" seal on `/colophon` with the
command to check it:

```sh
gh attestation verify oci://ghcr.io/OWNER/REPO:vX.Y.Z --repo OWNER/REPO
```

Run it with `DP_BASE_URL=https://dragonprincess.info` and a volume on `/data`,
behind anything that terminates TLS. `deploy/compose.yml` adds a Litestream
sidecar. `deploy/compose.coolify.yml` is the same for Coolify, which keeps no
config files: Litestream writes its own at startup. Its header lists what to
set in the Coolify UI. (The `compose` prefix is what lets Renovate find it.)

The runtime image is distroless: no shell. You don't need one. `exec` runs
the binary directly with the container's environment:

```sh
docker compose exec app /dragonprincess owner enroll      # one-time passkey link
docker compose exec app /dragonprincess backup /data/snap.db
docker compose exec app /dragonprincess owner reset --yes # lost every passkey
```

The image runs as `nonroot` (uid 65532). A named volume picks up the right
ownership automatically; for a bind mount, `chown 65532:65532` the host
directory first.

A local build works too, without the seal:

```sh
docker build --build-arg VERSION=$(git describe --tags) --build-arg COMMIT=$(git rev-parse HEAD) -t dragonprincess .
```

## Layout

```
cmd/                 CLI: serve, owner, backup, generate, seed
internal/content     The content model. These types are the API contract
internal/store       SQLite (modernc, CGO-free), embedded goose migrations
internal/api         Huma operations, auth middleware, security headers
internal/auth        WebAuthn ceremonies and sessions
internal/web         Themed pages, embedded SPA, meta injection, sitemap/RSS
internal/theme       Theme engine: load, render, assets, live reload
internal/markdown    Render + sanitize
themes/              One folder per theme, embedded in the binary
docs/openapi.json    Generated, committed
ui/                  Vite + React 19 + Tailwind 4; ui/src/sdk is generated
```
