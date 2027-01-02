# Every command of the project. `make help` lists them.
-include .env

WEB_PORT          ?= 3000
PORT              ?= 4000
LIBSQL_PORT       ?= 8090
LIBSQL_ADMIN_PORT ?= 8091
DB_NAME           ?= dev
API_URL           ?= http://127.0.0.1:$(PORT)
DATABASE_URL      ?= http://$(DB_NAME).localhost:$(LIBSQL_PORT)
TEST_LIBSQL_URL       ?= http://127.0.0.1:$(LIBSQL_PORT)
TEST_LIBSQL_ADMIN_URL ?= http://127.0.0.1:$(LIBSQL_ADMIN_PORT)
SMOKE_URL         ?= http://localhost:$(WEB_PORT)
# Everything is pure Go: no C compiler is needed.
CGO_ENABLED       ?= 0
export

# Tools, pinned here and nowhere else.
GOOSE         := go run -tags=no_clickhouse,no_mssql,no_mysql,no_postgres,no_sqlite3,no_vertica,no_ydb github.com/pressly/goose/v3/cmd/goose@v3.30.2
SQLC          := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0
OAPI_CODEGEN  := go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
# openapi-typescript does not accept TypeScript 7 yet, which the front uses.
OPENAPI_TS    := pnpm --package=typescript@5.9.3 --package=openapi-typescript@7.13.0 dlx openapi-typescript
VERCEL        := pnpm dlx vercel@69.12.0

.PHONY: help install db-up db-down db-create db-reset migrate migration dev-api dev-web generate generate-check \
        test test-api test-web typecheck lint format build e2e smoke deploy rollback

help: ## List the commands
	@grep -hE '^[a-z0-9-]+:.*## ' Makefile | awk -F ':.*## ' '{printf "%-16s %s\n", $$1, $$2}'

install: ## Install the dependencies from the lockfiles
	cd api && go mod download
	cd web && pnpm install --frozen-lockfile

db-up: ## Start the local libSQL server
	docker compose up -d libsql
	@./scripts/wait-http.sh $(TEST_LIBSQL_URL)/health

db-down: ## Stop the local libSQL server, the data stays
	docker compose down

db-create: db-up ## Create the local database DB_NAME if it is missing
	@./scripts/db-create.sh

db-reset: db-up ## Empty the local database DB_NAME and migrate it again
	@./scripts/db-create.sh --reset
	@DATABASE_URL=http://$(DB_NAME).localhost:$(LIBSQL_PORT) DATABASE_AUTH_TOKEN= ./scripts/migrate.sh

migrate: ## Apply the migrations to DATABASE_URL
	@./scripts/migrate.sh

migration: ## Create a migration: make migration name=add_users
	cd api && $(GOOSE) -dir migrations -s create $(name) sql

dev-api: ## Run the API
	cd api && go run ./cmd/api

dev-web: ## Run the front
	cd web && pnpm dev

generate: ## Generate the code from openapi.yaml and the SQL queries
	cd api && $(OAPI_CODEGEN) -config oapi-codegen.yaml ../openapi.yaml
	cd api && $(SQLC) generate
	cd web && $(OPENAPI_TS) ../openapi.yaml -o src/shared/api/schema.gen.ts

generate-check: generate ## Fail when the committed generated code is not up to date
	git diff --exit-code --stat -- api web

test: test-api test-web ## Run every unit and integration test

test-api: ## Run the Go tests, needs make db-up
	cd api && go test ./...

test-web: ## Run the front tests
	cd web && pnpm test

typecheck: ## Compile the API and check the front types
	cd api && go vet ./...
	cd web && pnpm typecheck

lint: ## Check style and common mistakes
	cd api && $(GOLANGCI_LINT) run ./...
	cd web && pnpm lint

format: ## Format the code
	cd api && $(GOLANGCI_LINT) fmt ./...
	cd web && pnpm format

build: ## Build the release files
	cd api && go build -trimpath -o bin/api ./cmd/api
	cd web && pnpm build

e2e: db-create build ## Run the end-to-end tests on the built product
	@./scripts/migrate.sh
	./scripts/e2e.sh $(args)

smoke: ## Check that SMOKE_URL is alive
	./scripts/smoke.sh

deploy: ## Deploy the current commit to production, normally run by the CI
	$(VERCEL) deploy --prod --yes --env APP_VERSION=$(or $(APP_VERSION),$(shell git rev-parse HEAD))

rollback: ## Restore a previous production deployment: make rollback to=<deployment url>
	$(VERCEL) rollback $(to) --yes
