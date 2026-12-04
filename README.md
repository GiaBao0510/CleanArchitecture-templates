# Go Clean Architecture Template

A reusable Go backend starter template built around Clean Architecture and dependency inversion. The repository demonstrates how to organize domain logic, application use cases, delivery adapters, persistence adapters, infrastructure, and dependency injection without coupling the business layer to specific technologies.

The sample application contains three domains:

- **User** — create, get, list, update, and delete users.
- **Product** — create, get, list, update, and delete products.
- **Order** — create, get, list, update, and delete orders.

The project has two executable entry points by design: an HTTP/gRPC API process and a background Kafka worker process.

> **Project status:** This repository is a learning and starter template. Review the setup notes and known repository issues near the end of this document before relying on the current Docker or worker commands.

## Table of Contents

- [Highlights](#highlights)
- [Technology Stack](#technology-stack)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Configuration](#configuration)
- [Local Development](#local-development)
- [Database and Migrations](#database-and-migrations)
- [Code Generation](#code-generation)
- [API Overview](#api-overview)
- [Kafka and Background Worker](#kafka-and-background-worker)
- [Testing](#testing)
- [Make Commands](#make-commands)
- [Adding a New Domain](#adding-a-new-domain)
- [Current Repository Notes](#current-repository-notes)

## Highlights

| Area | Implementation |
|---|---|
| Architecture | Clean Architecture with domain, use case, adapter, infrastructure, and bootstrap layers |
| Domains | User, Product, and Order |
| HTTP API | REST API built with Chi |
| RPC | gRPC services defined with Protocol Buffers |
| Realtime | WebSocket endpoint and a connection hub for user events |
| Messaging | Kafka producer and consumer using `segmentio/kafka-go` |
| Relational databases | PostgreSQL with pgx and MySQL with `database/sql` |
| Query generation | sqlc configurations for PostgreSQL and MySQL |
| Caching | Redis-backed repository decorators |
| Dependency injection | Google Wire |
| Configuration | YAML configuration with environment-variable overrides |
| Logging | Zap and slog logger implementations are present |
| Tests | Unit tests and a Testcontainers-based PostgreSQL integration-test setup |

## Technology Stack

- **Language:** Go (the module declares Go 1.26.0 in `go.mod`)
- **HTTP router:** [Chi](https://github.com/go-chi/chi)
- **RPC:** [gRPC](https://grpc.io/) and [Protocol Buffers](https://protobuf.dev/)
- **Database drivers:** [pgx](https://github.com/jackc/pgx) and [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)
- **SQL code generation:** [sqlc](https://sqlc.dev/)
- **Cache:** [go-redis](https://github.com/redis/go-redis)
- **Messaging:** [kafka-go](https://github.com/segmentio/kafka-go)
- **Dependency injection:** [Google Wire](https://github.com/google/wire)
- **Logging:** [Zap](https://github.com/uber-go/zap)
- **Configuration format:** YAML
- **Integration testing:** [Testcontainers for Go](https://github.com/testcontainers/testcontainers-go)

## Architecture

The application follows the Dependency Rule: source-code dependencies point towards the inner layers. Domain and use-case code should not depend on HTTP, gRPC, SQL drivers, Redis, or Kafka implementation details.

```mermaid
flowchart TB
    Client[HTTP / gRPC / WebSocket clients] --> Delivery[Delivery adapters]
    Kafka[Kafka] --> Consumer[Kafka consumer adapter]
    Delivery --> Usecase[Use cases]
    Consumer --> Usecase
    Usecase --> Domain[Domain entities and events]
    Usecase --> Ports[Repository and publisher ports]
    Ports --> Persistence[PostgreSQL / MySQL adapters]
    Ports --> Cache[Redis repository decorators]
    Ports --> Publisher[Kafka publisher adapter]
    Bootstrap[Bootstrap and Wire] -. assembles .-> Delivery
    Bootstrap -. assembles .-> Consumer
    Bootstrap -. assembles .-> Persistence
    Bootstrap -. assembles .-> Cache
    Bootstrap -. assembles .-> Publisher
```

### Layer responsibilities

| Layer | Responsibility |
|---|---|
| `domain` | Domain entities, domain events, shared types, and business invariants |
| `usecase` | Application workflows and the interfaces (ports) required by those workflows |
| `adapter/delivery` | Inbound adapters: REST handlers, gRPC servers, WebSocket handling, and Kafka consumers |
| `adapter/repository` | Outbound adapters: PostgreSQL/MySQL repositories, Redis decorators, and Kafka publishers |
| `infrastructure` | Technical resource creation, configuration loading, database/cache/messaging clients, and server primitives |
| `bootstrap` | Dependency assembly and application lifecycle composition |
| `cmd` | Executable entry points for the API and worker processes |

For example, a use case depends on a repository interface declared at the application boundary. PostgreSQL, MySQL, or a Redis-decorated repository can implement that interface. The use case does not need to know which implementation is selected.

## Project Structure

The following is a high-level view of the current repository:

```text
.
├── api/
│   └── proto/                  # Protobuf service definitions
├── cmd/
│   ├── api/                    # API entry point and Wire injector
│   └── worker/                 # Kafka worker entry point and Wire injector
├── configs/
│   ├── local.yaml              # Local application configuration
│   ├── buf.gen.yaml            # Protobuf generation configuration
│   ├── sqlc.postgre.yaml       # PostgreSQL sqlc configuration
│   └── sqlc.mysql.yaml         # MySQL sqlc configuration
├── db/
│   ├── migrations/
│   │   ├── postgres/
│   │   └── mysql/
│   └── queries/
│       ├── postgres/
│       └── mysql/
├── deployments/
│   └── docker/
│       └── docker-compose.yml  # Local infrastructure definition
├── gen/
│   ├── proto/                  # Generated gRPC/Protobuf code
│   └── sqlc/                   # Generated database code
├── internal/
│   ├── adapter/
│   │   ├── delivery/
│   │   │   ├── consumer/
│   │   │   ├── grpc/
│   │   │   ├── rest/
│   │   │   └── websocket/
│   │   └── repository/
│   │       ├── persistence/
│   │       │   ├── mysql/
│   │       │   ├── postgresql/
│   │       │   └── redis/
│   │       └── publisher/
│   │           └── kafka/
│   ├── bootstrap/
│   ├── domain/
│   │   ├── order/
│   │   ├── product/
│   │   ├── shared/
│   │   └── user/
│   ├── infrastructure/
│   └── usecase/
│       ├── order/
│       ├── product/
│       └── user/
├── pkg/                        # Reusable utility packages
├── test/
│   ├── integration/
│   └── testutil/
├── .env.example
├── Dockerfile
├── Makefile
└── go.mod
```

Generated files under `gen/` should be recreated from their source definitions rather than edited by hand.

## Prerequisites

Install the tools required for the workflows you intend to use:

- Go **1.26.0 or later**, matching the version declared in `go.mod`.
- Docker Engine and Docker Compose for local infrastructure and Testcontainers.
- GNU Make (or an equivalent Make implementation) for the provided Makefile.
- [Wire](https://github.com/google/wire) for dependency-injection code generation.
- [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html) for database-code generation.
- [Buf](https://buf.build/docs/installation/) and the Go Protobuf plugins for gRPC code generation.
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI for database migrations.
- [golangci-lint](https://golangci-lint.run/) if you want to run linting.

The current Dockerfile uses an older Go image than the module version. See [Current Repository Notes](#current-repository-notes).

## Configuration

Configuration is loaded from a YAML file and then overridden by environment variables:

1. Built-in defaults.
2. YAML file (by default, `configs/local.yaml`).
3. Environment variables.

Both `cmd/api` and `cmd/worker` load `.env` when it exists. The `.env` file is ignored by Git; use `.env.example` as a starting point.

### Set up local configuration

```bash
cp .env.example .env
```

Review the values in `.env` and `configs/local.yaml` before starting the application. In particular, make sure the database DSN, credentials, database name, Redis address, and Kafka broker list match the infrastructure you are running.

The main environment variables documented by `.env.example` are:

| Variable | Purpose |
|---|---|
| `APP_ENV` | Application environment |
| `HTTP_ADDRESS` | HTTP listen address |
| `GRPC_ADDRESS` | gRPC listen address |
| `DB_DRIVER` | Database driver: `postgres` or `mysql` |
| `DB_DSN` | Database connection string |
| `REDIS_ADDRESS` | Redis address |
| `REDIS_USERNAME`, `REDIS_PASSWORD`, `REDIS_DB` | Redis credentials and database index |
| `REDIS_CACHE_TTL` | Cache time-to-live |
| `KAFKA_BROKERS` | Comma-separated Kafka broker addresses |
| `KAFKA_USER_TOPIC` | User event topic |
| `KAFKA_WORKER_GROUP_ID` | Kafka consumer group |
| `KAFKA_SASL_USERNAME`, `KAFKA_SASL_PASSWORD` | Kafka SASL credentials |
| `JWT_SECRET` | JWT secret configuration value |
| `LOG_LEVEL`, `LOG_FORMAT` | Logging configuration |

To load a different YAML file, set `CONFIG_PATH`:

```bash
CONFIG_PATH=configs/local.yaml go run ./cmd/api
```

Do not commit real credentials, tokens, or production secrets.

## Local Development

### 1. Clone the repository

```bash
git clone https://github.com/GiaBao0510/CleanArchitecture-templates.git
cd CleanArchitecture-templates
```

### 2. Configure the application

```bash
cp .env.example .env
```

Edit `.env` and `configs/local.yaml` so that all connection settings match your local services. The example values are templates, not guaranteed credentials for the current Compose definition.

### 3. Start infrastructure

The Compose file is intended to provide PostgreSQL, MySQL, Redis, and Kafka:

```bash
make up
```

The current Compose file has formatting and health-check/credential inconsistencies. Fix the items listed in [Current Repository Notes](#current-repository-notes) before relying on this command.

### 4. Apply database migrations

The Makefile currently provides PostgreSQL migration targets. Set `DB_DNS` to the connection string for the target PostgreSQL database:

```bash
export DB_DNS='postgres://USER:PASSWORD@localhost:5432/DATABASE?sslmode=disable'
make migrate-up
```

To roll back one migration:

```bash
make migrate-down
```

MySQL migration files are present in `db/migrations/mysql/`, but corresponding MySQL Makefile targets have not been added yet.

### 5. Run the API

```bash
make run-api
```

This runs the API entry point using `configs/local.yaml` by default. The API process composes the REST and gRPC servers and their domain services.

### 6. Run the worker

The intended command is:

```bash
make run-worker
```

However, the current `cmd/worker/main.go` declares `package worker` rather than `package main`. Correct that package declaration before running the worker with `go run`.

## Database and Migrations

The repository contains persistence adapters for both supported database engines:

| Database | Driver / SQL package | Generated code |
|---|---|---|
| PostgreSQL | pgx v5 | `gen/sqlc/postgres/` |
| MySQL | `database/sql` with go-sql-driver/mysql | `gen/sqlc/mysql/` |

Database selection is controlled by `database.driver` in the YAML configuration or the `DB_DRIVER` environment variable. The repository bundle in `internal/bootstrap/` creates the selected database repositories for User, Product, and Order.

SQL schemas and queries are kept separately for each engine:

- PostgreSQL migrations: `db/migrations/postgres/`
- MySQL migrations: `db/migrations/mysql/`
- PostgreSQL queries: `db/queries/postgres/`
- MySQL queries: `db/queries/mysql/`

Use migrations that match the selected database engine. Do not apply PostgreSQL migration files to MySQL or vice versa.

## Code Generation

The repository includes Makefile targets for the main generators.

### Wire

Regenerate dependency-injection code:

```bash
make wire
```

This invokes Wire for both `cmd/api/wire/` and `cmd/worker/wire/`.

### sqlc

Generate database code for both database engines:

```bash
make sqlc
```

The command uses `configs/sqlc.postgre.yaml` and `configs/sqlc.mysql.yaml`.

### Protocol Buffers

The Protobuf definitions are located in `api/proto/`, and generated Go files are located in `gen/proto/`.

The portable command corresponding to the current Buf configuration is:

```bash
buf generate --template configs/buf.gen.yaml
```

The existing `make proto` recipe uses a Windows-style path separator. On Unix-like systems, use the command above or update the Makefile recipe to use `configs/buf.gen.yaml`.

## API Overview

### REST

The User, Product, and Order route files define CRUD endpoints intended to live under the `/api/v1` prefix. Check the route-group prefix in `internal/adapter/delivery/rest/route/routes.go` before running the server; the current code passes `api/v1` without a leading slash.

| Resource | Method | Route |
|---|---|---|
| Users | POST | `/api/v1/users/` |
| Users | GET | `/api/v1/users/` |
| User by ID | GET | `/api/v1/users/{id}` |
| User by ID | PUT | `/api/v1/users/{id}` |
| User by ID | DELETE | `/api/v1/users/{id}` |
| Products | POST | `/api/v1/products/` |
| Products | GET | `/api/v1/products/` |
| Product by ID | GET | `/api/v1/products/{id}` |
| Product by ID | PUT | `/api/v1/products/{id}` |
| Product by ID | DELETE | `/api/v1/products/{id}` |
| Orders | POST | `/api/v1/orders/` |
| Orders | GET | `/api/v1/orders/` |
| Order by ID | GET | `/api/v1/orders/{id}` |
| Order by ID | PUT | `/api/v1/orders/{id}` |
| Order by ID | DELETE | `/api/v1/orders/{id}` |

List endpoints accept `limit` and `offset` query parameters. The User handler defaults to a limit of 20 and caps it at 100.

Example request:

```bash
curl -X POST http://localhost:8080/api/v1/users/ \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com"}'
```

The handlers return JSON responses and use shared REST error/response helpers.

### gRPC

The Protobuf contracts are in:

- `api/proto/user/v1/user.proto`
- `api/proto/product/v1/product.proto`
- `api/proto/order/v1/order.proto`

The API process registers the `UserService`, `ProductService`, and `OrderService` services on one gRPC server. The default local gRPC address is `:50051`.

### WebSocket

The WebSocket handler is registered at:

```text
/ws/users
```

Connected clients are managed by a hub. User events received by the WebSocket event handler are broadcast to connected clients. Configure trusted frontend origins before exposing the endpoint across origins.

## Kafka and Background Worker

The API process creates a Kafka writer and publishes domain events through publisher adapters. The local configuration defines a user event topic and a worker consumer-group ID.

The worker process uses a Kafka reader and a `UserConsumer` to:

1. Fetch a message from the configured user topic.
2. Decode the event payload.
3. Dispatch supported user event types to the configured event handler.
4. Commit the Kafka offset after successful handling.

The current bootstrap handler logs received user events. It is an example handler, not a completed business-processing workflow. The consumer returns an error when message decoding or handling fails and does not commit that failed message.

## Testing

Run unit tests:

```bash
make test
```

Run tests with the race detector:

```bash
make test-race
```

Run the integration-test target:

```bash
make test-integration
```

The integration-test setup uses Testcontainers to start PostgreSQL. Docker must be available. See the repository notes below: the current integration test file name does not use Go's required `_test.go` suffix, so Go will not discover its test functions until the file is renamed.

## Make Commands

| Command | Purpose |
|---|---|
| `make help` | Print the Makefile help output |
| `make up` | Start the Docker Compose infrastructure |
| `make down` | Stop the Docker Compose infrastructure |
| `make logs` | Follow infrastructure logs |
| `make run-api` | Run the API process |
| `make run-worker` | Run the worker process (requires the package fix noted above) |
| `make build-api` | Build the API binary |
| `make build-worker` | Build the worker binary |
| `make wire` | Generate Wire dependency-injection code |
| `make sqlc` | Generate PostgreSQL and MySQL query code |
| `make proto` | Generate Protobuf code (fix the path separator as noted above) |
| `make test` | Run unit tests under `internal/` and `cmd/` |
| `make test-race` | Run unit tests with the race detector |
| `make test-integration` | Run the integration-test package with the integration build tag |
| `make migrate-up` | Apply PostgreSQL migrations |
| `make migrate-down` | Roll back one PostgreSQL migration |

The Makefile currently defines the lint recipe as `linit`, while `lint` is listed in `.PHONY`. Rename the target to `lint` (or update the phony declaration) before using a `make lint` command.

## Adding a New Domain

When adding a domain such as Invoice, follow the existing User, Product, and Order implementations as examples:

1. Define the domain entity, errors, and events under `internal/domain/invoice/`.
2. Define use-case workflows, DTOs, repository ports, and publisher ports under `internal/usecase/invoice/`.
3. Implement persistence adapters for PostgreSQL and MySQL under `internal/adapter/repository/persistence/`.
4. Add Redis cache behavior only when the domain requires it; keep it behind a repository decorator.
5. Add REST handlers and routes, and add a Protobuf contract and gRPC adapter if the domain needs RPC.
6. Add or extend Kafka event publishing/consumption only for the events and workflows that the domain actually needs.
7. Register providers and handlers in `internal/bootstrap/`, then update the relevant Wire injector.
8. Add migrations, sqlc queries, unit tests, and integration tests for the new domain.

Keep domain and use-case packages independent of delivery and infrastructure libraries. Assemble concrete implementations at the bootstrap/composition root.

## Current Repository Notes

The following issues were visible in the repository when this README was prepared. They are listed explicitly so that setup instructions do not imply that unverified commands are ready to run.

1. **README filename:** the repository had an empty file named `README`, but no `README.md`. This document is added as `README.md`.
2. **Go version mismatch:** `go.mod` declares Go 1.26.0, while the Dockerfile uses `golang:1.23-alpine`. Update the Docker build image to a compatible Go version.
3. **Dockerfile build-stage name:** the Dockerfile names its build stage `build` but later copies artifacts from `builder`. Make those stage names consistent.
4. **Docker Compose configuration:** the Kafka service is not nested under `services`; the MySQL `environment` block uses an inconsistent list/map shape; and the PostgreSQL health check uses credentials/database values that differ from the service's declared values. The Compose database credentials also need to be aligned with `configs/local.yaml` and `.env.example`.
5. **Worker entry point:** `cmd/worker/main.go` declares `package worker`. Change it to `package main` before using `go run ./cmd/worker` or building the worker executable.
6. **Integration test filename:** `test/integration/user.repository.test.go` should be renamed to a Go test filename such as `user_repository_test.go`. Go discovers test functions in files ending in `_test.go`.
7. **Makefile portability and targets:** `make proto` uses `configs\\buf.gen.yaml`; use `configs/buf.gen.yaml` for portable path handling. The lint recipe is named `linit` rather than `lint`.
8. **MySQL migration commands:** MySQL migration files exist, but the Makefile migration targets currently cover PostgreSQL only.
9. **REST route-group prefix:** `internal/adapter/delivery/rest/route/routes.go` currently calls `r.Route("api/v1", ...)` without the leading slash normally used by Chi route patterns. Change it to `/api/v1` and verify route registration before relying on the REST paths listed above.

These notes describe repository consistency issues, not architectural requirements. Address them before treating the Docker, worker, migration, or integration-test workflows as production-ready.

---

## License

No license file was present in the repository when this README was written. Add a `LICENSE` file if you intend to specify permissions for reuse or distribution.
