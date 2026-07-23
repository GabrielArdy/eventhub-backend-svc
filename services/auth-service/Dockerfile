## Multi-stage distroless build (16-devops-architecture.md / 20-adr.md).
## Build context is the repo root (Railway: Root Directory "/", Dockerfile
## Path "services/auth-service/Dockerfile"). proto/*.pb.go and this
## service's generated/sqlc output are gitignored
## (06-monorepo-structure.md §3.7) — this stage regenerates them from
## source instead of assuming they're already on disk. The repo's own
## go.work isn't copied either: it lists all 19 modules, most of which
## aren't in this build's context; a scoped go.work covering only what
## this image needs is generated instead.
FROM golang:1.25-alpine AS build
WORKDIR /src

# Pinned to the versions in 21-onboarding-guide.md so a container build
# produces the same generated code `make gen` would locally.
RUN go install github.com/bufbuild/buf/cmd/buf@v1.72.0 && \
    go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2 && \
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0
ENV PATH="/root/go/bin:${PATH}"

COPY pkg ./pkg
COPY proto ./proto
COPY services/auth-service ./services/auth-service

RUN go work init ./proto ./services/auth-service ./pkg/*
RUN cd proto && buf generate
RUN cd services/auth-service && sqlc generate

WORKDIR /src/services/auth-service
RUN go build -trimpath -ldflags="-s -w" -o /out/auth-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/auth-service /auth-service
COPY --from=build /src/services/auth-service/migrations /migrations
USER nonroot:nonroot
ENTRYPOINT ["/auth-service"]
