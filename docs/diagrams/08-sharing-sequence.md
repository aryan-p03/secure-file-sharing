# Sharing Sequence Diagram

This diagram shows how a file is shared by rewrapping the file key for a recipient while keeping plaintext and raw keys out of the server.

```mermaid
sequenceDiagram
    actor Owner as File Owner
    participant Client as Client
    participant UserEndpoint as UserEndpoint
    participant KeyService as KeyService
    participant CryptoService as CryptoService
    participant WebCrypto as WebCrypto
    participant AuthorizationMiddleware as AuthorizationMiddleware
    participant FileEndpoint as FileEndpoint
    participant FileService as FileService
    participant FileRepository as FileRepository
    participant UserRepository as UserRepository
    participant ShareRepository as ShareRepository
    participant AuditLogRepository as AuditLogRepository

    Owner->>Client: Search for recipient
    Client->>AuthorizationMiddleware: GET /api/v1/users<br/>(search users)
    AuthorizationMiddleware->>UserEndpoint: Authorized request
    UserEndpoint-->>Client: Matching users
    Owner->>Client: Select recipient and share file
    Client->>AuthorizationMiddleware: GET /api/v1/users/{userId}/public-key<br/>(get public key)
    AuthorizationMiddleware->>UserEndpoint: Authorized request
    UserEndpoint-->>Client: public_key
    Client->>KeyService: Import public_key
    KeyService->>WebCrypto: Import recipient public key
    WebCrypto-->>KeyService: Recipient key ready
    KeyService-->>Client: Recipient key loaded
    Client->>CryptoService: Rewrap encrypted_key
    CryptoService->>WebCrypto: Unwrap original encrypted_key
    CryptoService->>WebCrypto: Re-encrypt key for recipient
    WebCrypto-->>CryptoService: Recipient encrypted_key
    CryptoService-->>Client: Share payload ready
    Client->>AuthorizationMiddleware: POST /api/v1/files/{fileId}/shares<br/>(share file)
    AuthorizationMiddleware->>FileEndpoint: Authorized request
    FileEndpoint->>FileService: Create recipient share
    FileService->>FileRepository: Check file ownership
    FileRepository-->>FileService: Ownership confirmed
    FileService->>UserRepository: Check recipient exists
    UserRepository-->>FileService: Recipient confirmed
    FileService->>ShareRepository: Check existing recipient share
    ShareRepository-->>FileService: Not already shared
    FileService->>ShareRepository: Create share<br/>(encrypted_key)
    ShareRepository-->>FileService: Share stored
    FileService->>AuditLogRepository: Create audit log
    AuditLogRepository-->>FileService: Audit stored
    FileService-->>FileEndpoint: Sharing complete
    FileEndpoint-->>Client: Share succeeded
    Client-->>Owner: Recipient now has access
```
