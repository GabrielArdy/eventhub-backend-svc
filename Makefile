.PHONY: dev-up gen build test lint migrate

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
	./scripts/migrate.sh $(SERVICE)
