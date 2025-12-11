#!/bin/bash

# Benchmark script for Go vs Bun+Drizzle comparison
# Uses 'hey' for HTTP load testing

set -e

# Configuration
DURATION=${DURATION:-10}
CONCURRENCY=${CONCURRENCY:-50}
GO_URL=${GO_URL:-"http://localhost:3001"}
BUN_URL=${BUN_URL:-"http://localhost:3000"}

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  ORM Benchmark: Go/pgx vs Bun/Drizzle ${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""
echo "Duration: ${DURATION}s per endpoint"
echo "Concurrency: ${CONCURRENCY}"
echo ""

# Check if hey is installed
if ! command -v hey &> /dev/null; then
    echo -e "${RED}Error: 'hey' is not installed${NC}"
    echo "Install with: go install github.com/rakyll/hey@latest"
    echo "Or on macOS: brew install hey"
    exit 1
fi

# Endpoints to benchmark (matching Drizzle benchmark)
declare -a ENDPOINTS=(
    "/customers?limit=10&offset=0"
    "/customer-by-id?id=ALFKI"
    "/search-customer?term=Ernst"
    "/employees?limit=10&offset=0"
    "/employee-with-recipient?id=1"
    "/suppliers?limit=10&offset=0"
    "/supplier-by-id?id=1"
    "/products?limit=10&offset=0"
    "/product-with-supplier?id=1"
    "/search-product?term=Chai"
    "/orders-with-details?limit=10&offset=0"
    "/order-with-details?id=10248"
    "/order-with-details-and-products?id=10248"
)

# Function to run benchmark and extract metrics
run_benchmark() {
    local url=$1
    local name=$2
    
    echo -e "${YELLOW}Testing: ${name}${NC}"
    
    # Run hey and capture output
    result=$(hey -z ${DURATION}s -c ${CONCURRENCY} -m GET "${url}" 2>&1)
    
    # Extract key metrics
    rps=$(echo "$result" | grep "Requests/sec:" | awk '{print $2}')
    avg=$(echo "$result" | grep "Average:" | head -1 | awk '{print $2}')
    p99=$(echo "$result" | grep "99%" | awk '{print $2}')
    
    echo "  RPS: ${rps:-N/A}"
    echo "  Avg: ${avg:-N/A}"
    echo "  P99: ${p99:-N/A}"
    echo ""
    
    # Return for CSV
    echo "${rps:-0},${avg:-0},${p99:-0}"
}

# Create results directory
mkdir -p results
RESULTS_FILE="results/benchmark_$(date +%Y%m%d_%H%M%S).csv"
echo "endpoint,go_rps,go_avg,go_p99,bun_rps,bun_avg,bun_p99" > $RESULTS_FILE

# Run benchmarks
for endpoint in "${ENDPOINTS[@]}"; do
    echo -e "${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${GREEN}Endpoint: ${endpoint}${NC}"
    echo -e "${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    
    # Test Go server
    if curl -s -o /dev/null -w "%{http_code}" "${GO_URL}${endpoint}" | grep -q "200"; then
        echo -e "\n${BLUE}[Go/Fiber/pgx]${NC}"
        go_result=$(run_benchmark "${GO_URL}${endpoint}" "Go Server")
    else
        echo -e "${RED}Go server not responding${NC}"
        go_result="0,0,0"
    fi
    
    # Test Bun server (if running)
    if curl -s -o /dev/null -w "%{http_code}" "${BUN_URL}${endpoint}" | grep -q "200"; then
        echo -e "\n${BLUE}[Bun/Drizzle]${NC}"
        bun_result=$(run_benchmark "${BUN_URL}${endpoint}" "Bun Server")
    else
        echo -e "${YELLOW}Bun server not running, skipping${NC}"
        bun_result="0,0,0"
    fi
    
    # Write to CSV
    echo "${endpoint},${go_result},${bun_result}" >> $RESULTS_FILE
    
    echo ""
done

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Results saved to: ${RESULTS_FILE}${NC}"
echo -e "${GREEN}========================================${NC}"

# Generate summary
echo ""
echo -e "${BLUE}Quick Summary:${NC}"
echo ""
tail -n +2 $RESULTS_FILE | while IFS=',' read -r endpoint go_rps go_avg go_p99 bun_rps bun_avg bun_p99; do
    if [[ "$bun_rps" != "0" && "$go_rps" != "0" ]]; then
        ratio=$(echo "scale=2; $go_rps / $bun_rps" | bc 2>/dev/null || echo "N/A")
        echo "$endpoint: Go is ${ratio}x vs Bun"
    else
        echo "$endpoint: Go RPS=$go_rps (Bun not tested)"
    fi
done
