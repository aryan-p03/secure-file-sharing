# Download Sequence Diagram

This diagram shows the download flow from server-side authorization and encrypted object retrieval to client-side decryption and hash verification.

```mermaid
sequenceDiagram
    actor User
    participant Client as Client
    participant AuthorizationMiddleware as AuthorizationMiddleware
    participant FileEndpoint as FileEndpoint
    participant FileService as FileService
    participant ShareRepository as ShareRepository
    participant FileRepository as FileRepository
    participant AuditLogRepository as AuditLogRepository
    participant MinIO as MinIO
    participant CryptoService as CryptoService
    participant WebCrypto as WebCrypto

    User->>Client: Request download
    Client->>AuthorizationMiddleware: GET /api/v1/files/{fileId}/content<br/>(download file)
    AuthorizationMiddleware->>FileEndpoint: Authorized request
    FileEndpoint->>FileService: Retrieve encrypted file
    FileService->>ShareRepository: Check share access
    ShareRepository-->>FileService: Access confirmed
    FileService->>FileRepository: Read file<br/>(encrypted_file_name, size_in_bytes)
    FileRepository-->>FileService: File metadata returned
    FileService->>MinIO: Stream encrypted object by file_id
    MinIO-->>FileService: Encrypted object stream
    FileService->>AuditLogRepository: Create audit log
    AuditLogRepository-->>FileService: Audit stored
    FileService-->>FileEndpoint: Encrypted file response
    FileEndpoint-->>Client: Encrypted blob returned
    Client->>CryptoService: Decrypt file
    CryptoService->>WebCrypto: Unwrap encrypted_key with private key
    CryptoService->>WebCrypto: Decrypt encrypted_file_name
    CryptoService->>WebCrypto: Decrypt file bytes
    CryptoService->>WebCrypto: Verify file_hash (from file metadata)
    WebCrypto-->>CryptoService: Plaintext bytes + encrypted_file_name decrypted
    CryptoService-->>Client: Verified plaintext package
    Client-->>User: Plaintext file delivered locally
```
