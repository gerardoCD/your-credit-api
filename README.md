# Credit Decision & Management Service

A production-grade Go microservice for **Tu Credito** that manages clients, banks, and credit applications with concurrent processing, event-driven architecture, and full observability.

## Architecture Overview

```
HTTP Handlers (chi) --> Services (business logic) --> Cached Repositories --> Infrastructure
                                |                                                   |
                         Decision Engine                                  PostgreSQL (pgx)
                         Event Publisher ───────────────────────────────── Redis Streams
                                                                          Redis Cache / Lock
                                                                          Domain (entities, interfaces, errors)
```

**Key design decisions:**

- **Layered architecture** with strict dependency direction: handlers → services → repositories → infrastructure → domain
- **Constructor-based dependency injection** — no globals, no `init()`, fully testable
- **Domain errors** (`ErrNotFound`, `ErrValidation`, `ErrConflict`) mapped to HTTP status codes at the handler layer — no raw DB errors leak to the API
- **Interface-driven repositories** — PostgreSQL implementations are swappable; services only depend on interfaces
- **Cached repository wrappers** — Cache-aside pattern with Redis TTL for clients (5 min) and banks (10 min)
- **Custom Prometheus registry** — avoids global state conflicts in tests
- **Redis Streams** for event publishing (durable, with consumer groups) over Pub/Sub
- **Decision engine** — Rule-based credit routing to optimal banks with priority scoring

## How to Run

### Prerequisites
- Docker and Docker Compose

### Quick Start
```bash
docker compose up --build
```

The service starts at `http://localhost:8080`. PostgreSQL and Redis are provisioned automatically with health checks.

### Environment Variables

See [`.env.example`](.env.example) for all configuration options. Key variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP server port |
| `DB_HOST` | `postgres` | PostgreSQL host |
| `REDIS_ADDR` | `redis:6379` | Redis address |
| `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |
| `LOG_FORMAT` | `json` | Log format (json, text) |
| `ENABLE_PPROF` | `false` | Enable pprof endpoints |

### Database Migrations

Migrations run automatically on startup using embedded SQL files via `golang-migrate`. Migration files are in the [`migrations/`](migrations/) directory.

## API Reference

### System
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check (DB + Redis status) |
| `GET` | `/metrics` | Prometheus metrics |

### Clients
| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/clients` | Create a client |
| `GET` | `/api/v1/clients` | List clients (paginated: `?limit=20&offset=0`) |
| `GET` | `/api/v1/clients/{id}` | Get client by ID |
| `PUT` | `/api/v1/clients/{id}` | Update a client |
| `DELETE` | `/api/v1/clients/{id}` | Delete a client |

### Banks
| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/banks` | Create a bank |
| `GET` | `/api/v1/banks` | List banks (paginated) |
| `GET` | `/api/v1/banks/{id}` | Get bank by ID |
| `GET` | `/api/v1/banks/allocation` | Get current bank allocations (monetization) |

### Credits
| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/credits` | Create a credit (concurrent validation) |
| `GET` | `/api/v1/credits` | List all credits (paginated) |
| `GET` | `/api/v1/credits?client_id={id}` | List credits by client |
| `GET` | `/api/v1/credits/{id}` | Get credit by ID |
| `PATCH` | `/api/v1/credits/{id}/status` | Update credit status (distributed lock) |
| `POST` | `/api/v1/credits/evaluate` | Evaluate credit against decision rules |
| `POST` | `/api/v1/credits/batch-process` | Batch process credits (worker pool) |

### Reports
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/v1/reports/summary` | Aggregated credit event summary |

### Example: Create a Client
```bash
curl -X POST http://localhost:8080/api/v1/clients \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Juan Perez",
    "email": "juan@example.com",
    "birth_date": "1990-01-15",
    "country": "MX"
  }'
```

### Example: Create a Credit
```bash
curl -X POST http://localhost:8080/api/v1/credits \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "<client-uuid>",
    "bank_id": "<bank-uuid>",
    "min_payment": 1000.00,
    "max_payment": 5000.00,
    "term_months": 12,
    "credit_type": "AUTO"
  }'
```

## Concurrency Design

### Concurrent Credit Validation (errgroup)

When a credit is created, three validations run **concurrently** using `golang.org/x/sync/errgroup`:

1. **Client validation** — checks the client exists and is eligible (age >= 18)
2. **Bank validation** — checks the bank exists and accepts the credit type
3. **Eligibility scoring** — simulated calculation with 50-100ms latency

All three must complete within a **3-second timeout** (`context.WithTimeout`). If any fails, the context is cancelled and the other goroutines stop.

```
[Credit Create Request]
       |
   errgroup.Go ─── Client validation ─────┐
   errgroup.Go ─── Bank validation ────────┼── g.Wait() ── Persist ── Publish Event
   errgroup.Go ─── Eligibility score ──────┘
```

### Worker Pool (Batch Processing)

The `POST /api/v1/credits/batch-process` endpoint processes multiple credits concurrently:

- Uses `golang.org/x/sync/semaphore` with a configurable pool size (default: 5 workers)
- Each goroutine acquires a semaphore slot before processing
- Returns a summary: `{processed, failed, skipped}`
- All goroutines respect context cancellation

### Distributed Locking

Credit status updates use a **Redis-based distributed lock** (`SETNX` + Lua unlock script) to prevent race conditions when multiple instances try to update the same credit simultaneously.

### Decision Engine (Credit Routing)

The `POST /api/v1/credits/evaluate` endpoint routes credits to the optimal bank using a rule-based engine:

- Rules define credit type, amount bounds, preferred bank type (PRIVATE/GOVERNMENT), and a priority (0–100)
- The engine evaluates all matching rules sorted by priority and recommends the best bank
- Falls back to the first available bank if no preferred match is found
- Returns a score (0–1), the recommended bank, and reasoning

**Default rules:**
| Credit Type | Bank Type | Amount Range | Priority |
|-------------|-----------|-------------|----------|
| AUTO | PRIVATE | $0–500K | 80 |
| AUTO | GOVERNMENT | $500K–10M | 70 |
| MORTGAGE | GOVERNMENT | $0–50M | 90 |
| COMMERCIAL | PRIVATE | $0–100M | 85 |

### Event Consumer (Redis Streams)

A background consumer processes credit events using Redis Streams with consumer groups:

- **Stream**: `credit-events` with group `credit-service-group`
- Handlers registered for `credit.created`, `credit.approved`, `credit.rejected`
- Events are acknowledged after processing (at-least-once delivery)
- The **Reporter** aggregates events into a summary available at `GET /api/v1/reports/summary`

## Performance Notes

### Known Bottlenecks

1. **Database queries** — `COUNT(*)` for pagination runs a full table scan. At scale, consider approximate counts or cursor-based pagination.
2. **Redis single-instance** — Rate limiting and caching use a single Redis instance. For high availability, use Redis Sentinel or Cluster.
3. **Event publishing** — Redis Streams is single-threaded. For high-throughput event processing, consider Kafka or NATS.

### Optimizations Made

- **Connection pooling** — pgx pool with configurable min/max connections
- **Cache layer** — Banks list and client lookups cached in Redis to reduce DB load
- **Batch processing** — Worker pool prevents goroutine explosion
- **Efficient pagination** — `LIMIT`/`OFFSET` with indexes on sort columns
- **Custom Prometheus registry** — Avoids global mutex contention

### What to Optimize at Scale

- Replace `OFFSET` pagination with cursor-based (keyset) pagination
- Add read replicas for PostgreSQL
- Implement Redis Cluster for horizontal scaling
- Add circuit breakers for external service calls
- Consider sharding credits table by client_id

### pprof

Enable with `ENABLE_PPROF=true`. Endpoints available at `/debug/pprof/`.

### Benchmarks

```bash
make bench
```

The `BenchmarkCreditEligibility` test benchmarks the eligibility scoring function.

## Testing

### Run Unit Tests
```bash
make test
# or
go test -race -count=1 ./...
```

### Run Integration Tests
```bash
make test-integration
```
Integration tests use `testcontainers-go` to spin up real PostgreSQL and Redis instances.

### Test Coverage
```bash
make test-coverage
# Opens coverage.html in the browser
```

### Test Architecture

- **Unit tests** — All service methods tested with `testify/mock`. Mock implementations for every repository interface.
- **Handler tests** — HTTP handlers tested with `httptest.NewRecorder` and mocked services (client, credit, decision, report handlers).
- **Domain tests** — Validation logic, state machine transitions, error type matching.
- **Decision engine tests** — Rule matching, fallback behavior, scoring.
- **Monetization tests** — Bank capacity tracking and allocation.
- **Event reporter tests** — Event aggregation and summary generation.
- **Benchmark** — `BenchmarkCreditEligibility` for the scoring function.

## CI/CD

The GitHub Actions pipeline (`.github/workflows/ci.yml`) runs on push to `main`/`develop` and on PRs:

1. **Lint** — `golangci-lint` with errcheck, govet, staticcheck, and more
2. **Test** — Unit tests with race detector + integration tests against PostgreSQL and Redis service containers
3. **Build** — Binary compilation + Docker image build

## Project Structure

```
├── cmd/server/                  # Application entry point
├── internal/
│   ├── config/                  # Environment-based configuration
│   ├── domain/                  # Entities, interfaces, errors (zero dependencies)
│   ├── handler/                 # HTTP handlers, DTOs, router
│   ├── service/                 # Business logic, concurrency, worker pool
│   ├── repository/              # Cached repository wrappers (cache-aside pattern)
│   └── infrastructure/
│       ├── postgres/            # pgx-based PostgreSQL repository implementations
│       ├── redis/               # Redis cache and distributed locking
│       ├── event/               # Redis Streams publisher, consumer, reporter
│       └── decision/            # Rule-based credit routing engine
├── pkg/
│   ├── logger/                  # slog structured logging
│   ├── metrics/                 # Prometheus metrics (custom registry)
│   └── middleware/              # HTTP middleware (logging, rate limiting, etc.)
├── migrations/                  # SQL migration files (embedded)
├── Dockerfile                   # Multi-stage build
├── docker-compose.yml           # Full stack: app + PostgreSQL + Redis
└── .github/workflows/           # CI/CD pipeline
```

## AI Usage

**Why AI assistance was appropriate:**
- Accelerated implementation of well-known patterns (CRUD, middleware, Docker)
- Reduced boilerplate while maintaining consistent code style
- Allowed focus on architectural decisions and business logic design
- The developer reviewed, tested, and iterated on all AI-generated code
