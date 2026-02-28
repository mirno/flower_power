# Flower Power Auction Clock POC

Single-page auction clock prototype for flower lots, built with React + TypeScript.

## What this POC includes

- Round auction clock UI with **100 dots** and numeric labels only at **10-point marks**.
- Price progression from low to high in **10-cent steps** (`€0.10` ... `€1.00`).
- Bid placement in a **stack algorithm** (LIFO), including `push` and `pop` operations.
- Typed flower lot model with requested fields (`stamLengthCmMin`, `ripeness`, `amount`, `lightingStrategy`, `color`, `id`, `photo`, `company`, `country`, `location`, ...).
- Bid color selection and storage of bid stack + selected color in `localStorage`.
- OAuth2/OIDC authentication/authorization integration for SPA (Authorization Code + PKCE).
- Nix flake + direnv repository setup for reproducible local tooling.

Design inspiration reference:
- http://www.plantsgalore.com/gardens/netherlands/Netherlands_Aalsmeer-2002.htm

## Tech stack

- React 18
- TypeScript
- Vite
- TailwindCSS
- `react-oidc-context` + `oidc-client-ts`
- Go (backend services)
- Nix Flakes + direnv

## Repository setup

### 1. Enter the dev shell with Nix

```bash
nix develop
```

### 2. Enable direnv (optional but recommended)

```bash
direnv allow
```

`.envrc` uses:

```bash
use flake
```

### 3. Install packages and run

```bash
npm install
npm run dev
```

## OAuth2 / OIDC configuration

Copy `.env.example` to `.env` and adjust values for your OAuth provider:

```bash
cp .env.example .env
```

Required environment variables:

- `VITE_OAUTH_AUTHORITY`
- `VITE_OAUTH_CLIENT_ID`

Optional:

- `VITE_OAUTH_SCOPE` (default includes `auction:bid`)
- `VITE_OAUTH_REDIRECT_PATH`
- `VITE_OAUTH_POST_LOGOUT_REDIRECT_PATH`

If OAuth variables are not set, the app runs in a local **demo user** mode.

## Auction behavior

- Clock starts at `€0.10` and auto-increments every tick.
- Bids are allowed in 10-cent increments.
- A bid can only be placed once the clock reaches that amount.
- Each bid is pushed into a stack (`BidStack<T>`), and `Pop Last Bid` removes the stack top.
- Dot colors on the round clock reflect the latest bid color for each amount.

## Useful scripts

```bash
npm run dev
npm run build
npm run preview
npm run typecheck
```

## Make targets

```bash
make run      # start development server
make build    # production build
make test     # typecheck-based test gate
make preview  # preview built assets
make check    # test + build
make install  # npm install
make dev-shell
make catalog-test   # run Go tests for first backend service
make catalog-build  # build Go catalog service binary
make catalog-run    # run Go catalog service on :8080 (or PORT)
```

## Backend services (in progress)

- First implemented service: `services/catalog` (Flower Catalog / Insertion).
- Service docs: `services/catalog/README.md`
- API contracts:
  - `services/catalog/api/openapi.yaml`
  - `services/catalog/api/catalog.proto`

## GitHub Pages deployment

This repo can be deployed to a `gh-pages` branch from `dist/`.

```bash
make pages-info
make pages-build REPO_NAME=flower_power
make deploy-ghpages REPO_NAME=flower_power
```

Notes:
- `pages-build` sets Vite's `--base` to `/<repo-name>/`, creates `dist/.nojekyll`, and copies `dist/index.html` to `dist/404.html` for SPA routing fallback.
- If your remote is configured, `REPO_NAME` is inferred automatically from `origin`; otherwise pass it explicitly.
- After pushing, enable GitHub Pages in repository settings to serve from branch `gh-pages` and root `/`.

## Key files

- `src/types/flower.ts`
- `src/lib/bidStack.ts`
- `src/hooks/useAuctionClock.ts`
- `src/components/AuctionClock.tsx`
- `src/components/BidControls.tsx`
- `src/auth/oauthConfig.ts`
- `flake.nix`
- `.envrc`
