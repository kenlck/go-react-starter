export DATABASE_URL ?= postgres://starter:starter@127.0.0.1:54329/starter?sslmode=disable
.PHONY: setup db migrate generate test build dev
setup:
	npm --prefix web ci
	go mod download
	GOBIN=$(CURDIR)/bin go install github.com/air-verse/air@v1.63.4
db:
	docker compose up -d --wait db
migrate:
	go run ./cmd/migrate up
generate:
	go run ./cmd/schema > openapi.json.tmp && mv openapi.json.tmp openapi.json
	npm --prefix web run generate
test:
	go test ./...
	cd web && npx --no-install tsc --noEmit
build:
	npm --prefix web run build
	go build -trimpath -o bin/starter ./cmd/server
dev: export APP_ORIGIN ?= http://127.0.0.1:5173
dev: db migrate
	./scripts/dev.sh
