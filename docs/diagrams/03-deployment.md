# Deployment Diagram

This diagram shows the Docker Compose deployment topology, including Nginx serving the SPA and proxying API traffic to the backend.

```mermaid
flowchart TB
    subgraph client_environment[Client Environment]
        user[User]
        client[Client]
    end

    subgraph compose[Docker Compose Runtime]
        frontend[Frontend Container<br/>Vite build served by Nginx<br/>Port 80]
        backend[Backend Container<br/>Go API<br/>Port 8080]
        postgres[Postgres Container<br/>Port 5433->5432]
        minio[MinIO Container<br/>Ports 9000 and 9001]
        migrate[Migrate Tool Container<br/>Profiles: tools]
    end

    user --> client
    client -->|Load SPA + /api/v1 requests| frontend
    frontend -->|Proxy API requests| backend
    backend -->|SQL connections| postgres
    backend -->|Object storage API| minio
    migrate -->|One-off schema migrations| postgres
    backend -.startup dependency.-> postgres
    backend -.startup dependency.-> minio
```
