.PHONY: audit
audit: ## Runs checks for security vulnerabilities on dependencies (including transient ones)
	npm audit --audit-level=moderate

.PHONY: lint
lint: ## Runs ESlint on the codebase
	npm run lint

.PHONY: dev
dev: ## Starts the development server
	npm run dev