# Secure File Sharing

An end-to-end encrypted file sharing service built with Go, React, PostgreSQL, and MinIO.

---

## Repository Structure

```text
.
├── backend/                 # Go backend service
│   └── internal/            # Internal packages
│       ├── application/     # Use cases, DTOs, validation
│       ├── domain/          # Business domain models and errors
│       ├── infrastructure/  # DB, file storage, logger, security, token
│       ├── interfaces/      # HTTP server, handlers, middleware, API DTOs
│       └── mocks/           # Test mocks for domain and application
├── frontend/                # Frontend web app (React/TypeScript)
│   └── src/                 # Application source code
│       ├── app/             # App-level setup and providers
│       ├── components/      # Reusable UI components
│       ├── features/        # Feature-specific logic (auth, crypto, files)
│       └── lib/             # Shared utilities (API, auth, crypto)
├── testing/                 # Testing resources
│   └── perf/
│       └── backend/         # Backend k6 flows, fixtures, results, and observability provisioning
├── migrations/              # Database migration scripts
├── compose.yml              # Docker Compose configuration for local development
├── .github/                 # CI/CD workflows
└── Makefile                 # Commands for local development
```

---

## Architecture Diagrams

System and security diagrams are available in [docs/diagrams](docs/diagrams).

- [01-system-context.md](docs/diagrams/01-system-context.md)
- [02-threat-model.md](docs/diagrams/02-threat-model.md)
- [03-deployment.md](docs/diagrams/03-deployment.md)
- [04-er-diagram.md](docs/diagrams/04-er-diagram.md)
- [05-authentication-bootstrap-sequence.md](docs/diagrams/05-authentication-bootstrap-sequence.md)
- [06-upload-sequence.md](docs/diagrams/06-upload-sequence.md)
- [07-download-sequence.md](docs/diagrams/07-download-sequence.md)
- [08-sharing-sequence.md](docs/diagrams/08-sharing-sequence.md)

---

## Getting Started

### Prerequisites

Required (containerized local stack):

- [Docker](https://www.docker.com/) (with Docker Compose)

Optional (only if running tools/services outside Docker):

- [Go 1.26+](https://golang.org/doc/install)
- [Node.js 24+](https://nodejs.org/)
- [npm](https://www.npmjs.com/)
- [PostgreSQL 18+](https://www.postgresql.org/download/)
- [MinIO](https://github.com/minio/minio-go)
- [govulncheck](https://github.com/golang/vuln)
- [golangci-lint](https://github.com/golangci/golangci-lint)
- [pgAdmin](https://www.pgadmin.org/download/) (optional DB GUI)

### Running Locally

1. **Build and start containers:**

    ```sh
    make up
    ```

2. **View backend logs**

    ```sh
    make backend-logs
    ```

3. **Access the health endpoint**

    ```sh
    curl http://localhost:8080/health
    ```

    And you should get the following JSON response:

    ```json
    {
        "status": "healthy",
        "details": {
            "database": "healthy",
            "file_storage": "healthy"
        }
    }
    ```

4. **Open the frontend UI**

    Open [http://localhost](http://localhost) in your browser.

5. **Stop or restart containers**

    To stop containers:

    ```sh
    make down
    ```

    To restart containers:

    ```sh
    make restart
    ```

    Database migrations run automatically as part of `make up`.

---

## Development Commands

Backend commands live in [backend/Makefile](backend/Makefile). Frontend commands live in [frontend/Makefile](frontend/Makefile).

- **Backend:**

    ```sh
    cd backend && make build
    cd backend && make audit
    cd backend && make lint
    cd backend && make lint-openapi
    cd backend && make test
    ```

- **Frontend:**

    ```sh
    cd frontend && make dev
    cd frontend && make build
    cd frontend && make check
    cd frontend && make test-run
    cd frontend && make test-coverage
    cd frontend && make test-perf-crypto
    ```

---

## Performance Testing

Performance test documentation lives in [testing/README.md](testing/README.md).

- Backend k6 load tests: [testing/perf/backend/Makefile](testing/perf/backend/Makefile)
- Frontend crypto benchmark (Playwright): [frontend/tests/perf/README.md](frontend/tests/perf/README.md)

---

## OpenAPI Specification

- OpenAPI contract file: [backend/openapi/openapi.yaml](backend/openapi/openapi.yaml)

---

## Continuous Integration

This repository uses GitHub Actions for continuous integration.
On every pull request, the following checks are run automatically:

- **Backend:** `make audit`, `make lint`, `make lint-openapi`, `make build`, `make test`
- **Frontend:** `make audit`, `make check`, `make build`, `make test-coverage`

See the workflow files in [.github/workflows](.github/workflows).

---

## License

This project is licensed under the MIT License. See [LICENSE](./LICENSE) for details.
