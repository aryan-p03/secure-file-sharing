.PHONY: dev
dev: ## Starts the development server
	npm run dev

.PHONY: audit
audit: ## Runs checks for security vulnerabilities on dependencies (including transient ones)
	npm audit --audit-level=moderate

.PHONY: lint
lint: ## Runs ESlint on the codebase
	npm run lint

.PHONY: format
format: ## Formats the codebase using Prettier
	npm run format

.PHONY: format-check
format-check: ## Checks if the codebase is formatted using Prettier
	npm run format:check

.PHONY: typecheck
typecheck: ## Runs TypeScript type checking
	npm run typecheck

.PHONY: check
check: lint format-check typecheck ## Runs all checks (linting, formatting, type checking)