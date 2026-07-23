## Multi-stage distroless build (16-devops-architecture.md / 20-adr.md).
## Build context is the repo root (Railway: Root Directory "/", Dockerfile
## Path "apps/gateway/Dockerfile"). proto/*.pb.go and the gateway's
## oapi-codegen output are gitignored (06-monorepo-structure.md §3.7) —
## `make gen-module` regenerates them from source instead of assuming
## they're already on disk. The repo's own go.work isn't copied either:
## it lists all 19 modules, most of which aren't present in this build's
## context; a scoped go.work covering only what this image needs is
## generated instead.
FROM golang:1.25-alpine AS build
RUN apk add --no-cache make curl
WORKDIR /src

COPY Makefile ./
COPY pkg ./pkg
COPY proto ./proto
COPY api ./api
COPY apps/gateway ./apps/gateway

RUN make install-tools
RUN go work init ./proto ./apps/gateway ./pkg/*
RUN make gen-module MODULE=apps/gateway
RUN make build-module MODULE=apps/gateway OUT=/out/gateway

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/gateway /gateway
USER nonroot:nonroot
ENTRYPOINT ["/gateway"]
