set dotenv-load

# List recipes
default:
    @just --list

# Run the Go server (proxying to Vite) and Vite together. Open http://localhost:8080
dev:
    mprocs

# Regenerate docs/openapi.json and the TypeScript SDK in ui/src/sdk
sdk:
    go run . generate sdk

# Regenerate the code-highlighting stylesheet
chroma-css:
    go run . generate chroma-css

# Build the UI into internal/web/webdist (embedded by the Go build)
ui:
    cd ui && yarn install --immutable && yarn build

# Build the single binary, UI included
build: ui
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X github.com/DragonSecurity/dragonprincess/internal/buildinfo.Version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" -o dragonprincess .

# Everything CI runs
check:
    go vet ./...
    go test -race ./...
    cd ui && yarn typecheck && yarn lint
    just sdk-drift

# Fail if the committed spec or SDK no longer match the Go code
sdk-drift:
    go run . generate sdk
    git diff --exit-code -- docs/openapi.json ui/src/sdk

# Import markdown files as draft posts (existing slugs are skipped; pass --update to replace)
import *args:
    go run . posts import {{args}}

# Placeholder content for local development (empty database only)
seed:
    go run . seed

# Print a one-time passkey enrollment link
enroll:
    go run . owner enroll

# Snapshot the database
backup dest="backup-$(date +%Y%m%d-%H%M%S).db":
    go run . backup {{dest}}
