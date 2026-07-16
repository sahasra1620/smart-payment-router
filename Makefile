.PHONY: deps build run test lint swag docker-up docker-down migrate

# Download all dependencies
deps:
	go mod tidy

# Build the binary
build:
	go build -ldflags="-w -s" -o bin/server ./cmd/server

# Run locally (requires postgres + redis running)
run:
	go run ./cmd/server

# Run all tests with coverage
test:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Static analysis
lint:
	golangci-lint run ./...

# Generate Swagger docs
swag:
	swag init -g cmd/server/main.go -o docs

# Start all containers
docker-up:
	docker compose up --build -d

# Stop all containers
docker-down:
	docker compose down

# Run migrations only
migrate:
	docker compose run --rm migrate
