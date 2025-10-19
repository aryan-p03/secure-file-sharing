.PHONY: audit
audit: ## Runs checks for security vulnerabilities on dependencies (including transient ones)
	govulncheck ./...

.PHONY: lint
lint: ## Runs linter on the codebase
	golangci-lint run ./...

.PHONY: test
test: ## Runs unit tests including checks for race conditions and returns coverage
	go test -race -cover ./...