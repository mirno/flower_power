# Flower Catalog Service

First backend service implemented in Go for decoupling the platform.

## Scope

- Flower type registry (`POST /v1/flower-types`)
- Flower lot insertion (`POST /v1/lots`)
- Lot retrieval (`GET /v1/lots/{id}`)
- Provider ownership check (`X-Provider-ID` must match `providerId`)
- Idempotent lot insertion via `idempotencyKey`
- Domain event emission (`flower-type.registered`, `lot.inserted`)

## Architecture

Clean architecture + DDD layering:

- `internal/catalog/domain`: entities, invariants, domain event envelope
- `internal/catalog/application`: use-cases, ports, decorators, options
- `internal/catalog/infrastructure/memory`: in-memory adapters and repository factory
- `internal/catalog/infrastructure/httpapi`: HTTP transport adapter
- `cmd/catalogd`: composition root

Patterns used:

- Constructors: `domain.NewFlowerType`, `domain.NewLot`
- Functional options: `application.WithIDGenerator`, `application.WithClock`
- Decorator: `application.NewLoggingCommandServiceDecorator`
- Factory: `memory.NewRepositoryFactory`

## Contracts

- OpenAPI: `api/openapi.yaml`
- gRPC: `api/catalog.proto`

## Run and test

From repository root:

```bash
make catalog-test
make catalog-build
make catalog-run
```

Or directly:

```bash
cd services/catalog
GOCACHE=$(pwd)/.gocache go test ./...
```
