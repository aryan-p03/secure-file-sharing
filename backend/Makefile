.PHONY: audit
audit: ## Runs checks for security vulnerabilities on dependencies (including transient ones)
	govulncheck ./...

.PHONY: lint
lint: ## Runs linter on the codebase
	golangci-lint run ./...

.PHONY: lint-openapi
lint-openapi: ## Runs linter on the OpenAPI spec
	redocly lint openapi/openapi.yaml --config .redocly.yaml

.PHONY: build
build: ## Builds the backend application
	go build ./...

.PHONY: test
test: ## Runs unit tests including checks for race conditions and returns coverage
	go test -race -cover ./...