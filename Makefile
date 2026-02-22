SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

.PHONY: help dev-shell install run dev build test preview check clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make <target>\n\nTargets:\n"} /^[a-zA-Z_-]+:.*##/ {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

dev-shell: ## Enter the Nix flake development shell
	nix develop

install: ## Install npm dependencies
	npm install

run: ## Run the SPA in development mode
	npm run dev

dev: run ## Alias for run

build: ## Build production assets
	npm run build

test: ## Run project checks (TypeScript typecheck)
	npm run typecheck

preview: ## Preview the production build locally
	npm run preview

check: test build ## Run test + build in sequence

clean: ## Remove generated build artifacts
	rm -rf dist .vite
