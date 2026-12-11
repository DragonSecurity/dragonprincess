# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# 1. UI → internal/web/webdist
FROM node:26.15.0-alpine@sha256:86e5f875d14818ce8131f24a3e8936c20694140045b8f03b645e60534852424e AS ui
WORKDIR /src/ui
# Node 25+ no longer bundles Corepack; install a pinned one to run the Yarn
# version named in package.json's packageManager field.
# renovate: datasource=github-releases depName=nodejs/corepack
ARG COREPACK_VERSION=0.37.0
RUN npm install -g --no-fund --no-audit corepack@${COREPACK_VERSION} && corepack enable
COPY ui/package.json ui/yarn.lock ui/.yarnrc.yml ./
RUN yarn install --immutable
COPY ui/ ./
RUN mkdir -p ../internal/web/webdist && yarn build

# 2. One static, CGO-free binary with the UI embedded
FROM golang:1.27-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui /src/internal/web/webdist ./internal/web/webdist
# VERSION and COMMIT describe any build. REPOSITORY, IMAGE and RUN_ID are set
# only by the release workflow, which also attests the image; together they
# turn on the colophon's "signed build" panel.
ARG VERSION=dev
ARG COMMIT=
ARG REPOSITORY=
ARG IMAGE=
ARG RUN_ID=
RUN BI=github.com/DragonSecurity/dragonprincess/internal/buildinfo && \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X $BI.Version=${VERSION} -X $BI.Commit=${COMMIT} -X $BI.Repository=${REPOSITORY} -X $BI.Image=${IMAGE} -X $BI.RunID=${RUN_ID}" \
      -o /out/dragonprincess . && \
    mkdir -p /out/data

# 3. Distroless, non-root. The database lives on the /data volume.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=go /out/dragonprincess /dragonprincess
# An empty /data owned by nonroot (65532): a new named volume inherits this
# ownership. A bind mount does not, so chown the host directory to 65532.
COPY --from=go --chown=65532:65532 /out/data /data
ENV DP_DATA_DIR=/data DP_ADDR=:8080 DP_FRONTEND=embed
# The base image already runs as nonroot; saying so keeps it true if the base
# ever changes, and lets scanners see it.
USER nonroot:nonroot
VOLUME /data
EXPOSE 8080
# No shell or curl in distroless: the binary probes its own /readyz, which
# also checks the database.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/dragonprincess", "healthcheck"]
ENTRYPOINT ["/dragonprincess"]
CMD ["serve"]
