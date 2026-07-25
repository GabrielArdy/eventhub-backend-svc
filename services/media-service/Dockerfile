## Multi-stage distroless build (16-devops-architecture.md / 20-adr.md).
## Build context is the repo root (Railway: Root Directory "/", Dockerfile
## Path "services/media-service/Dockerfile"). This service's generated/sqlc
## output is gitignored (06-monorepo-structure.md §3.7) — `make gen-module`
## regenerates it from source instead of assuming it's already on disk.
## media-service itself is HTTP-only (no gRPC surface at all —
## 03-file-upload-service.md's own reasoning: multipart doesn't fit gRPC
## well), but `make gen-module`'s first step unconditionally regenerates
## every proto package, so proto/ is still copied into the build context
## like every other service's Dockerfile. The repo's own go.work isn't
## copied either: it lists every service's module, most of which aren't
## present in this build's context; a scoped go.work covering only what
## this image needs is generated instead.
FROM golang:1.25-alpine AS build
RUN apk add --no-cache make curl
WORKDIR /src

COPY Makefile ./
COPY pkg ./pkg
COPY proto ./proto
COPY services/media-service ./services/media-service

RUN make install-tools
RUN go work init ./proto ./services/media-service ./pkg/*
RUN make gen-module MODULE=services/media-service
RUN make build-module MODULE=services/media-service OUT=/out/media-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/media-service /media-service
COPY --from=build /src/services/media-service/migrations /migrations
USER nonroot:nonroot
ENTRYPOINT ["/media-service"]
