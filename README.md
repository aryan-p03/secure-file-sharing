# Secure File Sharing System

A secure file sharing system built with Go, PostgreSQL and Docker.

---

## Repository Structure

```text
.
├── .github/
│   └── workflows/                # CI/CD workflow configurations
├── backend/
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   ├── main.go                   # Backend entry point
│   ├── Makefile
│   └── internal/
│       ├── application/          # Business logic and use cases
│       ├── domain/               # Interfaces and domain models
│       ├── infrastructure/       # Auth, Config, File Storage, Database and Logger
│       ├── interfaces/           # HTTP server and handlers
│       └── mocks/                # Auto generated mocks for testing
├── docker-compose.yml
├── LICENSE
├── Makefile
├── migrations/                   # Database setup for development
└── README.md
```

---

## Getting Started

### Prerequisites

- [Docker](https://www.docker.com/)
- [Go 1.25+](https://golang.org/doc/install)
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

2. **Populate database tables**

    ```sh
    make migrate-up
    ```

3. **View backend logs**

    ```sh
    make backend-logs
    ```

4. **Access the health endpoint**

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

5. **Stop or restart containers**

    To stop containers:

    ```sh
    make down
    ```

    To restart containers:

    ```sh
    make restart
    ```

    To drop all database tables:

    ```sh
    make migrate-down
    ```

---

## Development Commands

See backend [Makefile](./backend/Makefile) for all available commands:

- **Audit dependencies for vulnerabilities:**
  
    ```sh
    cd backend && make audit
    ```

- **Run code linter:**
  
    ```sh
    cd backend && make lint
    ```

- **Run unit tests with race detection and coverage:**
  
    ```sh
    cd backend && make test
    ```

---

## Continuous Integration

This repository uses GitHub Actions for continuous integration.  
On every pull request, the following checks are run automatically:

- **Audit:** Scans Go dependencies for vulnerabilities.
- **Lint:** Runs golangci-lint to check code quality.
- **Test:** Executes unit tests with race detection and coverage.

See the [CI workflow file](.github/workflows/ci.yml) for details.

---

## License

This project is licensed under the MIT License. See [LICENSE](./LICENSE) for details.
