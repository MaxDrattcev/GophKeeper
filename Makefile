.PHONY: help build build-server build-client test test-cover run-server run-client \
        docker-up docker-down docker-logs docker-wait docker-reset migrate clean generate-proto

BIN_DIR      := bin
VERSION      ?= dev
BUILD_DATE   := $(shell date -u +%Y-%m-%d)
LDFLAGS      := -X main.Version=$(VERSION) -X main.BuildDate=$(BUILD_DATE)

SERVER_CONFIG ?= config/server_config.docker.yaml
DATABASE_URL  ?= postgres://gophkeeper:gophkeeper@localhost:5432/goph_keeper?sslmode=disable

help: ## Show available targets
	@grep -E '^[a-zA-Z0-9_-]+:.*##' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

build: build-server build-client ## Build server and client binaries

build-server: ## Build server binary
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/server ./cmd/server

build-client: ## Build client binary with version ldflags
	@mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/gophkeeper ./cmd/client

TEST_PACKAGES := ./internal/client/app ./internal/client/crypto ./internal/client/payload \
	./internal/client/storage/sqlite ./internal/config ./internal/environment \
	./internal/grpc ./internal/grpc/authctx ./internal/grpc/dto ./internal/grpc/interceptor \
	./internal/grpctls ./internal/logger ./internal/repository/retry ./internal/service \
	./internal/token ./internal/validate

test: ## Run unit tests
	go test $(TEST_PACKAGES)

test-cover: ## Run unit tests with coverage report (target >= 70%)
	go test $(TEST_PACKAGES) -coverprofile=coverage.out
	@go tool cover -func=coverage.out | tail -1

COMPOSE_TEST := docker compose -p gophkeeper-test -f docker-compose.test.yml

test-integration: ## Run integration tests (requires Docker)
	$(COMPOSE_TEST) up -d --wait
	INTEGRATION_SKIP_DOCKER=1 go test -tags=integration ./tests/integration/... -v -count=1 -timeout 5m
	$(COMPOSE_TEST) down -v

test-integration-local: ## Run integration tests against already running test stack
	INTEGRATION_SKIP_DOCKER=1 go test -tags=integration ./tests/integration/... -v -count=1 -timeout 5m

test-all: test test-integration ## Run unit and integration tests

docker-up: ## Start PostgreSQL and MinIO containers
	docker compose up -d

docker-down: ## Stop and remove containers (keep volumes)
	docker compose down

docker-logs: ## Follow docker compose logs
	docker compose logs -f

docker-wait: ## Wait until postgres and minio are healthy
	@echo "Waiting for PostgreSQL..."
	@until docker compose exec -T postgres pg_isready -U gophkeeper -d goph_keeper >/dev/null 2>&1; do sleep 1; done
	@echo "Waiting for MinIO..."
	@until curl -sf http://localhost:9000/minio/health/live >/dev/null 2>&1; do sleep 1; done
	@echo "Infrastructure is ready."

docker-reset: ## Stop containers and remove volumes
	docker compose down -v

run-server: docker-up docker-wait ## Start infra and run gRPC server
	go run ./cmd/server -c $(SERVER_CONFIG)

generate-certs: ## Generate dev TLS certificates in certs/
	@mkdir -p certs
	@openssl genrsa -out certs/ca.key 4096 2>/dev/null
	@openssl req -x509 -new -nodes -key certs/ca.key -sha256 -days 825 -out certs/ca.crt \
		-subj "/CN=GophKeeper CA"
	@openssl genrsa -out certs/server.key 4096 2>/dev/null
	@openssl req -new -key certs/server.key -out certs/server.csr \
		-subj "/CN=localhost"
	@openssl x509 -req -in certs/server.csr -CA certs/ca.crt -CAkey certs/ca.key \
		-CAcreateserial -out certs/server.crt -days 825 -sha256
	@rm -f certs/server.csr certs/ca.srl
	@echo "TLS certificates generated in certs/"

run-server-tls: docker-up docker-wait generate-certs ## Start infra and run gRPC server with TLS
	SERVER_TLS_ENABLED=true SERVER_TLS_CERT_FILE=certs/server.crt SERVER_TLS_KEY_FILE=certs/server.key \
	go run ./cmd/server -c $(SERVER_CONFIG)

run-client-tls: ## Run CLI client with TLS (pass ARGS)
	CLIENT_TLS_ENABLED=true CLIENT_TLS_CA_FILE=certs/ca.crt CLIENT_TLS_SERVER_NAME=localhost \
	go run ./cmd/client $(ARGS)

run-client: ## Run CLI client (pass ARGS, e.g. make run-client ARGS="version")
	go run ./cmd/client $(ARGS)

migrate: ## Apply DB migrations manually (server also migrates on start)
	migrate -path migrations/postgres -database "$(DATABASE_URL)" up

migrate-down: ## Roll back all migrations
	migrate -path migrations/postgres -database "$(DATABASE_URL)" down

generate-proto: ## Regenerate protobuf and gRPC code with Opaque API
	protoc --proto_path=. \
		--go_out=. --go_opt=paths=source_relative \
		--go_opt=default_api_level=API_OPAQUE \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/gophkeeper/auth.proto api/proto/gophkeeper/keeper.proto

clean: ## Remove build artifacts and coverage file
	rm -rf $(BIN_DIR) coverage.out gophkeeper server

# Cross-compilation helpers
build-linux: ## Build client for Linux amd64
	GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/gophkeeper-linux ./cmd/client

build-windows: ## Build client for Windows amd64
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/gophkeeper.exe ./cmd/client

build-macos: ## Build client for macOS arm64
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/gophkeeper-macos ./cmd/client
