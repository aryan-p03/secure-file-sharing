# Threat Model Diagram

This diagram shows key assets, trust boundaries, major threats, and existing mitigations for the secure file sharing platform.

```mermaid
flowchart LR
    attacker[External Attacker]
    user[Authenticated User]

    subgraph client_boundary[Client Trust Boundary]
        client[Client App]
        crypto[WebCrypto and Key Material]
        plaintext[Plaintext File Content]
        tokens[Session Cookies]
    end

    subgraph server_boundary[Server Trust Boundary]
        api[Backend API]
        db[(Postgres Metadata)]
        obj[(MinIO Encrypted Objects)]
        logs[(Audit Logs)]
    end

    attacker -.->|Network interception or replay attempts| api
    attacker -.->|Malicious upload payload attempts| api
    attacker -.->|Credential stuffing attempts| api

    user --> client
    client -->|Encrypted payload and metadata| api
    api --> db
    api --> obj
    api --> logs

    client -->|Client-side encryption and decryption| crypto
    crypto --> plaintext
    tokens -->|HttpOnly cookies| api

    t0[Threat: network interception or replay]
    t1[Threat: token theft via XSS]
    t2[Threat: unauthorized file access]
    t3[Threat: ciphertext tampering]
    t4[Threat: missing accountability]
    t5[Threat: malicious upload payload]
    t6[Threat: credential stuffing]

    m0a[Implemented: HttpOnly session cookies]
    m0b[Required: Secure and SameSite cookies, TLS termination]
    m1[Implemented: HttpOnly auth cookies]
    m2[Implemented: share and ownership checks]
    m3[Implemented: SHA-256 file hash verification]
    m4[Implemented: audit event logging]
    m5a[Implemented: upload size limit and required field validation]
    m5b[Required: content-type and malware scanning]
    m6[Required: auth rate limiting and login throttling]

    t0 --> m0a
    t0 --> m0b
    t1 --> m1
    t2 --> m2
    t3 --> m3
    t4 --> m4
    t5 --> m5a
    t5 --> m5b
    t6 --> m6

    m0a --> api
    m0b --> api
    m2 --> api
    m3 --> client
    m4 --> logs
    m5a --> api
    m5b --> api
    m6 --> api
```
