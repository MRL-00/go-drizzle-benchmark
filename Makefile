.PHONY: all build run dev test benchmark clean docker-up docker-down migrate

# Build the Go server
build:
	go build -o bin/server ./cmd/main.go

# Run in development mode (no prefork)
dev:
	PREFORK=false go run ./cmd/main.go

# Run in production mode (with prefork)
run:
	PREFORK=true go run ./cmd/main.go

# Run tests
test:
	go test -v ./...

# Start database with Docker
docker-up:
	docker-compose up -d postgres
	@echo "Waiting for PostgreSQL to be ready..."
	@sleep 5
	@echo "Database ready!"

# Start Go server with Docker
docker-go:
	docker-compose up -d --build postgres go-server
	@echo "Go server running on http://localhost:3001"

# Start Bun server with Docker
docker-bun:
	docker-compose up -d --build postgres bun-server
	@echo "Bun server running on http://localhost:3000"

# Start everything with Docker (both servers)
docker-all:
	docker-compose up -d --build
	@echo "Go server running on http://localhost:3001"
	@echo "Bun server running on http://localhost:3000"

# Stop Docker services
docker-down:
	docker-compose down

# Run migrations manually (if not using docker-entrypoint-initdb.d)
migrate:
	psql $(DATABASE_URL) -f migrations/001_schema.sql
	psql $(DATABASE_URL) -f migrations/002_seed.sql

# Run benchmarks (requires hey to be installed)
benchmark:
	chmod +x scripts/benchmark.sh
	./scripts/benchmark.sh

# Quick benchmark with both servers
quick-bench:
	@echo "Running quick benchmark..."
	@echo ""
	@echo "=== Go Server (localhost:3001) ==="
	hey -z 10s -c 50 http://localhost:3001/customers?limit=10
	@echo ""
	@echo "=== Bun Server (localhost:3000) ==="
	hey -z 10s -c 50 http://localhost:3000/customers?limit=10

# Benchmark only Go server
bench-go:
	@echo "Benchmarking Go server..."
	GO_URL=http://localhost:3001 BUN_URL=http://localhost:9999 ./scripts/benchmark.sh

# Benchmark only Bun server
bench-bun:
	@echo "Benchmarking Bun server..."
	GO_URL=http://localhost:9999 BUN_URL=http://localhost:3000 ./scripts/benchmark.sh

# Install bun dependencies
bun-install:
	cd drizzle-bun && bun install

# Run bun server locally (for development)
bun-dev:
	cd drizzle-bun && DATABASE_URL=postgres://postgres:postgres@localhost:5432/benchmark bun run dev

# Install dependencies
deps:
	go mod download
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf results/

# Install hey for benchmarking
install-hey:
	go install github.com/rakyll/hey@latest

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Show help
help:
	@echo "Available targets:"
	@echo ""
	@echo "  Go Server:"
	@echo "    build       - Build the Go server"
	@echo "    dev         - Run in development mode (single process)"
	@echo "    run         - Run in production mode (prefork)"
	@echo ""
	@echo "  Bun/Drizzle Server:"
	@echo "    bun-install - Install Bun dependencies"
	@echo "    bun-dev     - Run Bun server locally"
	@echo ""
	@echo "  Docker:"
	@echo "    docker-up   - Start PostgreSQL container"
	@echo "    docker-go   - Start PostgreSQL + Go server"
	@echo "    docker-bun  - Start PostgreSQL + Bun server"
	@echo "    docker-all  - Start everything (both servers)"
	@echo "    docker-down - Stop all containers"
	@echo ""
	@echo "  Benchmarks:"
	@echo "    benchmark   - Run full benchmark suite (both servers)"
	@echo "    quick-bench - Quick benchmark (both servers)"
	@echo "    bench-go    - Benchmark Go server only"
	@echo "    bench-bun   - Benchmark Bun server only"
	@echo ""
	@echo "  Other:"
	@echo "    migrate     - Run database migrations"
	@echo "    deps        - Download Go dependencies"
	@echo "    clean       - Clean build artifacts"
	@echo "    install-hey - Install hey benchmarking tool"
