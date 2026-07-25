.PHONY: dev-up gen build test lint migrate migrate-all-up migrate-all-down seed seed-all install-tools gen-module build-module

# Every service that has its own migrations directory
# (06-monorepo-structure.md §3.7) — order matters for migrate-all-down:
# reversed from migrate-all-up so a service isn't torn down before
# whatever depends on it.
SERVICES := auth-service event-service ticketing-service payment-service attendance-service reporting-service notification-service media-service

# Services with dev seed data (scripts/seed.sh). Deliberately a subset of
# SERVICES: no order/payment data is ever seeded, so ticketing-service and
# payment-service have nothing here.
SEED_SERVICES := auth-service event-service

dev-up:
	./scripts/dev-up.sh

gen:
	./scripts/gen.sh

build:
	go build ./...

test:
	go test ./...

lint:
	golangci-lint run ./...

migrate:
	./scripts/migrate.sh $(SERVICE) $(DIRECTION)

migrate-all-up:
	@for svc in $(SERVICES); do \
		echo "==> $$svc up"; \
		./scripts/migrate.sh $$svc up || exit 1; \
	done

# goose's "down" reverts one migration step per invocation, not a
# service's whole history — fine today since every service has exactly
# one migration file (down == fully empty), but if any service ever
# accumulates more than one, this needs to loop per-service until goose
# reports nothing left to revert (or migrate.sh needs a down-to 0 mode).
migrate-all-down:
	@for svc in $(shell echo $(SERVICES) | tr ' ' '\n' | tac | tr '\n' ' '); do \
		echo "==> $$svc down"; \
		./scripts/migrate.sh $$svc down || exit 1; \
	done

seed:
	./scripts/seed.sh $(SERVICE)

seed-all:
	@for svc in $(SEED_SERVICES); do \
		echo "==> $$svc seed"; \
		./scripts/seed.sh $$svc || exit 1; \
	done

# Pinned to the versions in 21-onboarding-guide.md so a container build
# produces the same generated code `make gen` would locally. Idempotent —
# safe to call from a Dockerfile build stage or a fresh dev machine alike.
#
# buf and sqlc are fetched as prebuilt release binaries, not `go install`ed
# — buf's module graph alone (cel-go, quic-go, a Docker client, an LSP
# implementation) compiles into several GB of build cache per image,
# which multiplies across every service's Dockerfile for no benefit none
# of that code ships in the final binary. protoc-gen-go/-grpc and
# oapi-codegen are tiny, plain-protobuf-codegen modules, so `go install`
# stays cheap for those. Hardcoded to linux/amd64: that's what Railway's
# build servers run, regardless of the host architecture doing the build.
install-tools:
	curl -fsSL -o /usr/local/bin/buf \
		https://github.com/bufbuild/buf/releases/download/v1.72.0/buf-Linux-x86_64
	chmod +x /usr/local/bin/buf
	curl -fsSL https://github.com/sqlc-dev/sqlc/releases/download/v1.29.0/sqlc_1.29.0_linux_amd64.tar.gz \
		| tar -xz -C /usr/local/bin sqlc
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0

# gen-module regenerates proto + this module's sqlc/oapi-codegen output —
# the container-build equivalent of `make gen`, scoped to one module
# (MODULE=services/auth-service or MODULE=apps/gateway) since a Docker
# build context for a single service doesn't have every module's source,
# only this one's + the shared pkg/*/proto it was COPYed alongside. Must
# run after `go work init ./proto ./$(MODULE) ./pkg/*` (own step, not
# folded in here, since a real dev checkout already has a repo-wide
# go.work and shouldn't get a second one).
gen-module:
	cd proto && buf generate
	@if [ -f $(MODULE)/sqlc.yaml ]; then cd $(MODULE) && sqlc generate; fi
	@if [ -f $(MODULE)/oapi-codegen.yaml ]; then cd $(MODULE) && oapi-codegen -config oapi-codegen.yaml ../../api/gateway/openapi.yaml; fi

# build-module compiles one module's cmd/ entrypoint to OUT — the
# Dockerfile's one-line build step (MODULE=services/auth-service
# OUT=/out/auth-service).
build-module:
	cd $(MODULE) && go build -trimpath -ldflags="-s -w" -o $(OUT) ./cmd
