SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

PORT ?= 5173
GIT_REMOTE ?= origin
PAGES_BRANCH ?= gh-pages
GH_PAGES_DIR ?= .gh-pages
REPO_SLUG ?= $(shell git remote get-url $(GIT_REMOTE) 2>/dev/null | sed -E 's#^.*[:/]([^/]+/[^/]+)$$#\1#' | sed -E 's#\.git$$##')
REPO_NAME ?= $(if $(REPO_SLUG),$(notdir $(REPO_SLUG)),flower_power)
PAGES_BASE ?= /$(REPO_NAME)/

.PHONY: help dev-shell install run dev build test preview check pages-info pages-build deploy-ghpages clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make <target>\n\nTargets:\n"} /^[a-zA-Z_-]+:.*##/ {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

dev-shell: ## Enter the Nix flake development shell
	nix develop

install: ## Install npm dependencies
	npm install

run: ## Run the SPA in development mode (PORT=$(PORT))
	npm run dev -- --host 127.0.0.1 --port $(PORT)

dev: run ## Alias for run

build: ## Build production assets
	npm run build

test: ## Run project checks (TypeScript typecheck)
	npm run typecheck

preview: ## Preview the production build locally
	npm run preview

check: test build ## Run test + build in sequence

pages-info: ## Print inferred GitHub Pages settings
	@echo "remote      : $(GIT_REMOTE)"
	@echo "repo slug   : $(if $(REPO_SLUG),$(REPO_SLUG),<unknown>)"
	@echo "repo name   : $(REPO_NAME)"
	@echo "pages base  : $(PAGES_BASE)"
	@echo "pages branch: $(PAGES_BRANCH)"

pages-build: ## Build SPA for GitHub Pages (sets Vite --base and creates SPA 404 fallback)
	npm run build -- --base "$(PAGES_BASE)"
	cp -f dist/index.html dist/404.html
	touch dist/.nojekyll

deploy-ghpages: pages-build ## Deploy dist/ to gh-pages branch using a git worktree
	@git rev-parse --is-inside-work-tree >/dev/null 2>&1 || { echo "Not a git repo"; exit 1; }
	@git remote get-url $(GIT_REMOTE) >/dev/null 2>&1 || { echo "No '$(GIT_REMOTE)' remote set"; exit 1; }
	rm -rf "$(GH_PAGES_DIR)"
	git worktree add -B "$(PAGES_BRANCH)" "$(GH_PAGES_DIR)"
	find "$(GH_PAGES_DIR)" -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} +
	cp -a dist/. "$(GH_PAGES_DIR)/"
	cd "$(GH_PAGES_DIR)" && git add . && (git commit -m "Deploy flower auction clock SPA" || true) && git push -u "$(GIT_REMOTE)" "$(PAGES_BRANCH)"
	git worktree remove "$(GH_PAGES_DIR)"

clean: ## Remove generated build artifacts
	rm -rf dist .vite "$(GH_PAGES_DIR)"
