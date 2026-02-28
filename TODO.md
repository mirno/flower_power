# Decoupling TODO (Per Service)

## Service Build Order

1. [x] Flower Catalog / Insertion Service (foundation for lots + flower types)
2. [ ] Registration / Authentication Service
3. [ ] Auction Core Service (Clock + Auction + Provider FIFO Queue)
4. [ ] Bid Ledger Service (event sourcing + history projections)
5. [ ] API Gateway / BFF
6. [ ] Front-End domain split and migration to new APIs

## Cross-Service Foundations

- [ ] Define canonical domain events: `lot.inserted`, `queue.updated`, `auction.opened`, `bid.placed`, `auction.closed`, `auction.settled`.
- [ ] Choose event transport (`NATS` or `Kafka`) and delivery guarantees.
- [ ] Publish OpenAPI contracts for sync APIs and AsyncAPI contracts for event topics.
- [ ] Enforce correlation IDs, tracing headers, and structured logging across services.
- [ ] Define CI/CD pipeline template for each Go service (lint, unit tests, integration tests, image build).

## Service: Registration / Authentication (Providers + Buyers)

- [ ] Define user and organization model (`provider`, `buyer`, `operator`) and role mappings.
- [ ] Implement registration workflows for providers and buyers.
- [ ] Integrate external OIDC provider and token verification flow.
- [ ] Expose authorization claims required by auction commands and queue operations.
- [ ] Add audit trail for registration changes and role updates.

## Service: Flower Catalog / Insertion

- [] Design initial schema for flower types and lots in domain model (`FlowerType`, `Lot`).
- [] Build lot insertion API with validation and idempotency keys.
- [] Add provider ownership checks on lot insert/update operations.
- [] Emit `flower-type.registered` and `lot.inserted` events for downstream consumers.
- [ ] Extend schema with advanced quality attributes and team-specific taxonomies.
- [ ] Emit `lot.updated` events after lot update endpoint is introduced.
- [ ] Add query endpoints optimized for Auction Core lot preloading.

## Service: Auction Core (Clock + Auction + Provider FIFO Queue)

- [ ] Define aggregates: `ProviderQueue`, `AuctionLot`, `ClockSession`.
- [ ] Implement strict FIFO queue behavior per provider with deterministic ordering.
- [ ] Implement auction state machine (`queued -> open -> sold|expired|withdrawn`).
- [ ] Implement clock engine with pause/resume and deterministic tick progression.
- [ ] Validate bids against price step, active time window, and actor permissions.
- [ ] Persist state transitions and outbox events atomically.
- [ ] Emit lifecycle events for every queue/clock/bid state transition.

## Service: Bid Ledger (Event Sourcing + History)

- [ ] Define immutable event schema for bids and auction lifecycle events.
- [ ] Implement append-only event store writes with optimistic concurrency.
- [ ] Build projection workers for timeline/history and analytics read models.
- [ ] Provide query endpoints for lot history, provider performance, and audit views.
- [ ] Add replay tooling for rebuilding projections from event streams.

## Service: Front-End

- [ ] Split UI into domain-focused modules (buyer console, provider portal, operator console).
- [ ] Migrate direct SPA data access to API Gateway contracts only.
- [ ] Add websocket client for live clock, queue, and bid updates.
- [ ] Add role-aware routing and authorization guards.
- [ ] Add UX fallback for degraded service mode (read-only when commands are unavailable).

## Platform / Operations

- [ ] Define local dev topology with Docker Compose or Nix-based service orchestration.
- [ ] Add centralized metrics, traces, and logs dashboards per service.
- [ ] Define SLOs for auction latency, bid acceptance latency, and clock drift.
- [ ] Add disaster recovery procedure for event store and read-model rebuilds.
