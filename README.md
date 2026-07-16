# Smart Payment Router

A production-quality backend microservice that intelligently routes payment requests to the optimal payment gateway using a configurable, rule-based engine.

Built to demonstrate backend engineering skills for roles at Juspay, Razorpay, PhonePe, Google, and Amazon.

---

## Project Overview

This service sits between merchants and multiple payment gateways. It does **not** process payments — it **decides** where each payment should go.

```
Merchant
   │
   ▼
Smart Payment Router
   │
   ├── Rule Engine (8 rules evaluated in order)
   │       ├── Filter: Gateway DOWN
   │       ├── Filter: Unsupported payment method
   │       ├── Filter: Amount outside gateway limits
   │       ├── Filter: Latency exceeds threshold
   │       ├── Select: Merchant preferred gateway
   │       ├── Select: Highest success rate
   │       ├── Select: Lowest latency
   │       └── Select: Fallback (first by priority)
   │
   ├── Gateway Simulator (Alpha / Beta / Gamma)
   │       └── Returns SUCCESS / FAILURE / TIMEOUT with configurable probabilities
   │
   ├── Retry + Fallback Logic
   │       ├── Retry once on TIMEOUT (Rule 7)
   │       └── Automatic fallback on continued failure (Rule 8)
   │
   └── Routing History (every decision persisted to PostgreSQL)
```

---

## Architecture

Clean Architecture with clear separation of concerns:

```
cmd/server/          — entrypoint, dependency wiring, HTTP server
internal/
  config/            — Viper config, DB pool, Redis client
  models/            — GORM models (Merchant, Gateway, RoutingHistory)
  repositories/      — data-access interfaces + GORM implementations
  router/
    engine.go        — rule chain executor
    factory.go       — builds engine with canonical rule order
    types.go         — RoutingRequest, RoutingResult, Rule interface
    rules/           — one file per rule (8 rules)
  gateway/           — gateway simulators (Alpha, Beta, Gamma)
  services/          — RoutingService, GatewayHealthService
  handlers/          — Gin HTTP handlers
  middleware/        — Zap request logger, panic recovery
  utils/             — logger initialisation
migrations/          — versioned SQL up/down files
tests/
  mocks/             — repository test doubles
  fixtures/          — gateway/merchant builders
  rules_test.go      — unit tests for every rule
  engine_test.go     — integration tests through the full rule chain
  routing_service_test.go
  models_test.go
docs/                — Swagger / OpenAPI spec
```

---

## Sequence Diagram

```mermaid
sequenceDiagram
    participant M  as Merchant
    participant R  as Router API
    participant E  as Rule Engine
    participant DB as PostgreSQL
    participant C  as Redis Cache
    participant G  as Gateway Simulator

    M->>R: POST /api/v1/route
    R->>E: Route(request)
    E->>DB: GetMerchant(merchant_id)
    E->>DB: ListActiveGateways()
    E->>E: Run rule chain (8 rules)
    E-->>R: RoutingResult{gateway, reason}

    R->>C: Check gateway health cache
    alt Cache hit
        C-->>R: Gateway health data
    else Cache miss
        R->>DB: GetGateway(id)
        DB-->>R: Gateway
        R->>C: Set cache (TTL=60s)
    end

    R->>G: Simulate call to selected gateway
    alt SUCCESS
        G-->>R: SUCCESS + latency
    else TIMEOUT
        G-->>R: TIMEOUT
        R->>G: Retry once (Rule 7)
        alt Retry SUCCESS
            G-->>R: SUCCESS
        else Retry FAILURE
            R->>G: Call fallback gateway (Rule 8)
            G-->>R: Result
        end
    end

    R->>DB: INSERT routing_history
    R->>C: Invalidate gateway health cache
    R-->>M: RoutingHistory{gateway, reason, status, latency}
```

---

## Routing Rules

| # | Rule | Type |
|---|------|------|
| 1 | If merchant has a preferred gateway, use it (unless DOWN) | Selector |
| 2 | Choose gateway with highest success rate | Selector |
| 3 | Skip gateway if average latency exceeds threshold | Filter |
| 4 | Never choose a DOWN gateway | Filter |
| 5 | Skip gateway if payment amount exceeds its limit | Filter |
| 6 | Skip gateway if it does not support the payment method | Filter |
| 7 | Retry once on timeout | Retry |
| 8 | On retry failure, automatically pick a fallback gateway | Fallback |

---

## Database Schema

```sql
-- merchants
id VARCHAR(50) PK
name VARCHAR(255)
preferred_gateway VARCHAR(50)
routing_strategy  VARCHAR(50)   -- preferred | success_rate | lowest_latency | round_robin
retry_count       INT
active            BOOLEAN

-- gateways
id VARCHAR(50) PK
name VARCHAR(255)
status           VARCHAR(20)    -- UP | DOWN | DEGRADED
priority         INT
success_rate     DECIMAL(5,2)
failure_rate     DECIMAL(5,2)
average_latency  DECIMAL(10,2)
request_count    BIGINT
last_failure_at  TIMESTAMPTZ
supports_upi     BOOLEAN
supports_cards   BOOLEAN
supports_net_banking BOOLEAN
maximum_amount   DECIMAL(12,2)
minimum_amount   DECIMAL(12,2)

-- routing_history
id               BIGSERIAL PK
payment_id       VARCHAR(100)
merchant_id      VARCHAR(50)
amount           DECIMAL(12,2)
payment_method   VARCHAR(20)    -- UPI | CARD | NET_BANKING
selected_gateway VARCHAR(50)
fallback_gateway VARCHAR(50)
routing_reason   VARCHAR(50)    -- PREFERRED_GATEWAY | HIGHEST_SUCCESS_RATE | LOWEST_LATENCY | FALLBACK | RETRY_SUCCESS
retry_count      INT
latency_ms       DECIMAL(10,2)
status           VARCHAR(20)    -- SUCCESS | FAILED | TIMEOUT | RETRIED
error_message    TEXT
created_at       TIMESTAMPTZ
```

---

## API Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/route` | Route a payment to the optimal gateway |
| `GET` | `/api/v1/route/:id` | Get routing decision by payment ID |
| `GET` | `/api/v1/history` | Paginated routing history |
| `GET` | `/api/v1/gateways` | List all gateways |
| `GET` | `/api/v1/gateways/health` | Live gateway health metrics (Redis-cached) |
| `PATCH` | `/api/v1/gateways/:id/status` | Update gateway status |
| `PATCH` | `/api/v1/merchant/:id` | Update merchant configuration |
| `GET` | `/health` | Service liveness probe |
| `GET` | `/swagger/*` | Swagger UI |

### POST /api/v1/route

```json
{
  "payment_id":     "pay_001",
  "merchant_id":    "merchant_01",
  "amount":         2500,
  "payment_method": "UPI"
}
```

Response:

```json
{
  "success": true,
  "data": {
    "id":               1,
    "payment_id":       "pay_001",
    "merchant_id":      "merchant_01",
    "amount":           2500,
    "payment_method":   "UPI",
    "selected_gateway": "gw_alpha",
    "fallback_gateway": "",
    "routing_reason":   "PREFERRED_GATEWAY",
    "retry_count":      0,
    "latency_ms":       132.4,
    "status":           "SUCCESS",
    "created_at":       "2024-01-01T10:00:00Z"
  }
}
```

---

## Docker Setup

Prerequisites: Docker Desktop

```bash
# Clone and start everything (Postgres + Redis + Migrations + App)
git clone <repo>
docker compose up --build

# Service is available at http://localhost:8080
# Swagger UI at http://localhost:8080/swagger/index.html
```

```bash
# Stop
docker compose down

# Reset volumes (wipe DB)
docker compose down -v
```

---

## Local Development

Prerequisites: Go 1.22+, PostgreSQL, Redis

```bash
# Install dependencies
make deps

# Copy and edit config
cp .env.example .env

# Run migrations
make migrate

# Generate Swagger docs
make swag

# Start server
make run
```

---

## Testing

```bash
# Run all tests with race detector and coverage
make test

# View coverage report
open coverage.html
```

Tests cover:
- Every routing rule in isolation
- Full rule chain integration (8 scenarios)
- Routing service: history persistence, retry, fallback, inactive merchant
- Model behaviour: `SupportsMethod`, `IsAvailable`

---

## Gateway Simulators

| Gateway | Success % | Timeout % | Failure % | Avg Latency | Max Amount |
|---------|-----------|-----------|-----------|-------------|------------|
| Gateway Alpha | 90% | 3% | 7% | 80–180ms | ₹10,00,000 |
| Gateway Beta | 80% | 7% | 13% | 150–280ms | ₹5,00,000 |
| Gateway Gamma | 70% | 10% | 20% | 300–500ms | ₹2,50,000 |

Probabilities are configurable via `gateway.DefaultConfigs()` in `internal/gateway/simulator.go`.

---

## Seed Data

Three merchants and three gateways are seeded automatically via migrations:

| Merchant | Strategy | Preferred Gateway |
|----------|----------|-------------------|
| Acme Corp (`merchant_01`) | `preferred` | Gateway Alpha |
| Beta Retail (`merchant_02`) | `success_rate` | — |
| Gamma Stores (`merchant_03`) | `lowest_latency` | — |

---

## Configuration

All configuration is via environment variables (see `.env.example`):

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_PORT` | `8080` | HTTP listen port |
| `APP_ENV` | `development` | `development` or `production` |
| `DB_HOST` | — | PostgreSQL host |
| `LATENCY_THRESHOLD_MS` | `300` | Max acceptable gateway latency |
| `RETRY_ENABLED` | `true` | Enable retry on timeout |
| `CACHE_TTL_SECONDS` | `60` | Redis cache TTL for gateway health |

---

## Design Patterns Used

- **Strategy Pattern** — routing strategies (preferred, success_rate, lowest_latency) as interchangeable rules
- **Chain of Responsibility** — rule engine evaluates rules sequentially until one resolves
- **Repository Pattern** — all data access behind interfaces, enabling mock injection in tests
- **Factory Pattern** — `BuildEngine()` constructs the canonical rule chain
- **Dependency Injection** — all dependencies passed via constructors, no global state

---

## Future Improvements

- **Circuit breaker** — auto-open circuit after N consecutive gateway failures
- **Weighted round-robin** — distribute load proportional to gateway success rate
- **A/B routing** — send a percentage of traffic to a new gateway for canary testing
- **Prometheus metrics** — expose latency histograms and error rates per gateway
- **gRPC interface** — high-throughput alternative to HTTP for internal service calls
- **Rate limiting** — per-merchant request throttling via Redis token bucket
- **Admin dashboard** — real-time gateway health visualisation
