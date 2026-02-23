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
├── migrations/              # Database migration scripts
├── compose.yml              # Docker Compose configuration for local development
├── .github/                 # CI/CD workflows
└── Makefile                 # Commands for local development
```

---

## Getting Started

### Prerequisites

- [Docker](https://www.docker.com/)
- [Go 1.26+](https://golang.org/doc/install)
- [Node.js 24+](https://nodejs.org/) (frontend runtime)
- [npm](https://www.npmjs.com/) (frontend package manager)
- [PostgreSQL 18+](https://www.postgresql.org/download/) (backend database)
- [pgAdmin](https://www.pgadmin.org/download/) (**optional** for database GUI)
- [MinIO](https://github.com/minio/minio-go) (File Storage)
- [govulncheck](https://github.com/golang/vuln) (Go dependency audit)
- [golangci-lint](https://github.com/golangci/golangci-lint) (Go linter)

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

4. **Stop or restart containers**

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

- **Backend audit/lint/test:**
  
    ```sh
    cd backend && make audit
    cd backend && make lint
    cd backend && make test
    ```

- **Frontend dev server:**

    ```sh
    cd frontend && make dev
    ```

- **Frontend checks (lint/format/typecheck):**

    ```sh
    cd frontend && make check
    ```

---

## Continuous Integration

This repository uses GitHub Actions for continuous integration.  
On every pull request, the following checks are run automatically:

- **Backend:** `make audit`, `make lint`, `make test`
- **Frontend:** `make audit`, `make check`

See the workflow files in [.github/workflows](.github/workflows).

---

## License

This project is licensed under the MIT License. See [LICENSE](./LICENSE) for details.
