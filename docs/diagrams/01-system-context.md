# System Context Diagram

This diagram shows the main actors, the client and server trust boundaries, and where plaintext and ciphertext are handled across the platform.

```mermaid
flowchart LR
    user[User]

    subgraph client_boundary[Client Trust Boundary - sees plaintext and keys]
        client[Client<br/>React App]
        webcrypto[WebCrypto<br/>Plaintext handling + key use]
    end

    subgraph server[Server Trust Boundary - sees ciphertext only]
        api[Backend API<br/>Authentication + authorization]
        pg[(Postgres<br/>Users, files, folders, shares, audit_logs)]
        minio[(MinIO<br/>Encrypted objects via object_name)]
    end

    user --> client
    client -.->|Uses WebCrypto for plaintext and key operations| webcrypto
    client -->|Ciphertext only| api
    api -->|SQL: users, files, folders,<br/>shares, audit_logs| pg
    api -->|Object storage via object_name| minio
```
