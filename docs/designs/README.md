# Flower Power Architecture Design

This folder contains the first decoupling design in C4 + PlantUML.

## Service boundaries (v1)

1. Auction Core Service:
clock, auction state machine, and provider FIFO queue are grouped because they need low-latency coordination and strong consistency on lot state.
2. Registration & Auth Service:
provider/buyer registration and access control.
3. Flower Catalog Service:
flower type registry and flower lot insertion.
4. Bid Ledger Service:
event-sourced bidding history with query projections.
5. API Gateway / BFF:
single ingress for web front-end and live websocket updates.
6. Web Front-End:
buyer/provider/operator UX, decoupled from back-end services.

## Diagram index

- `systems.puml`: C4 Level 1 system context.
- `containers.puml`: C4 Level 2 containers and data stores.
- `auction-core-components.puml`: C4 Level 3 components for Auction Core.

## Generate diagrams

Use make targets:

```bash
make design-svg
make design-png
make design-all
```

Output is written to `docs/designs/out`.
