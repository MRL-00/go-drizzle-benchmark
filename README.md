# Go vs Bun+Drizzle Benchmark

A benchmark comparison between **Go (Fiber + pgx)** and **Bun (Drizzle ORM)** using a Northwind-style database schema.

## Why This Benchmark?

Drizzle ORM claims that Bun + Drizzle outperforms Go. This project provides a fair apples-to-apples comparison using:

| Aspect | Go Implementation | Bun Implementation |
|--------|------------------|-------------------|
| Runtime | Go 1.23 | Bun |
| Web Framework | Fiber v2 | Hono |
| Database Driver | pgx v5 (native) | Bun.SQL (native) |
| Query Style | Prepared statements | Prepared statements |
| Multi-process | Prefork mode | Cluster mode |

## Project Structure

```
.
├── cmd/
│   └── main.go              # Entry point
├── internal/
│   ├── db/
│   │   └── db.go            # Database connection & prepared statements
│   ├── handlers/
│   │   └── handlers.go      # HTTP handlers
│   └── models/
│       └── models.go        # Data models
├── migrations/
│   ├── 001_schema.sql       # Database schema
│   └── 002_seed.sql         # Sample data
├── scripts/
│   └── benchmark.sh         # Benchmarking script
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── README.md
```

## Quick Start

### Prerequisites

- Go 1.23+
- Docker & Docker Compose
- `hey` for benchmarking (`go install github.com/rakyll/hey@latest`)

### 1. Start the Database

```bash
make docker-up
```

This starts PostgreSQL and runs migrations automatically.

### 2. Run the Go Server

Development mode (single process):
```bash
cp .env.example .env
make dev
```

Production mode (prefork - multiple processes):
```bash
PREFORK=true make run
```

### 3. Run Benchmarks

Quick test:
```bash
make quick-bench
```

Full benchmark suite:
```bash
make benchmark
```

## API Endpoints

All endpoints match the Drizzle benchmark:

| Endpoint | Description |
|----------|-------------|
| `GET /customers?limit=X&offset=Y` | List customers with pagination |
| `GET /customer-by-id?id=X` | Get single customer |
| `GET /search-customer?term=X` | Full-text search customers |
| `GET /employees?limit=X&offset=Y` | List employees |
| `GET /employee-with-recipient?id=X` | Employee with manager (JOIN) |
| `GET /suppliers?limit=X&offset=Y` | List suppliers |
| `GET /supplier-by-id?id=X` | Get single supplier |
| `GET /products?limit=X&offset=Y` | List products |
| `GET /product-with-supplier?id=X` | Product with supplier (JOIN) |
| `GET /search-product?term=X` | Full-text search products |
| `GET /orders-with-details?limit=X&offset=Y` | Orders with aggregated details |
| `GET /order-with-details?id=X` | Single order with details |
| `GET /order-with-details-and-products?id=X` | Order with nested products |
| `GET /cpu` | CPU/memory stats |

## Running Against Drizzle

To compare with the Drizzle implementation:

1. Clone the Drizzle benchmark repo and run their Bun server on port 3000
2. Run this Go server on port 3001
3. Run the benchmark script:

```bash
GO_URL=http://localhost:3001 BUN_URL=http://localhost:3000 ./scripts/benchmark.sh
```

## Docker Deployment

Run everything in Docker:

```bash
make docker-all
```

This starts:
- PostgreSQL on port 5432
- Go server on port 3001

## Performance Tuning

### Go Server

The Go server is optimized with:
- **Fiber** - One of the fastest Go web frameworks
- **pgx** - Native PostgreSQL driver with prepared statement caching
- **Prefork mode** - Multiple processes (like Bun's cluster mode)
- **Connection pooling** - Min 4, Max 20 connections

### PostgreSQL

Docker Compose includes PostgreSQL tuning:
- Increased shared_buffers (256MB)
- Parallel query workers enabled
- Optimized for SSD (random_page_cost=1.1)

## Expected Results

Based on typical benchmarks, you should see:

- **Simple queries** (customer-by-id): Go is typically 1.5-2x faster
- **List queries** (customers, products): Similar performance
- **Complex JOINs** (order-with-details-and-products): Go is typically 1.2-1.5x faster
- **Full-text search**: Similar (bottlenecked by PostgreSQL)

The performance difference comes from:
1. Go's compiled nature vs Bun's JIT
2. Fiber's fasthttp vs Hono's fetch API
3. pgx's efficient binary protocol vs Bun.SQL

## Adding More Data

For more realistic benchmarks, you can load the full Northwind dataset:

```bash
# Download and import full Northwind data
curl -O https://raw.githubusercontent.com/pthom/northwind_psql/master/northwind.sql
psql $DATABASE_URL -f northwind.sql
```

## Troubleshooting

### Database connection refused
```bash
# Check if PostgreSQL is running
docker-compose ps

# Check logs
docker-compose logs postgres
```

### hey not found
```bash
go install github.com/rakyll/hey@latest
# Or on macOS:
brew install hey
```

### Port already in use
```bash
# Change ports in .env or docker-compose.yml
PORT=3002 make run
```

## License

MIT
