# Upload Sequence Diagram

This diagram shows the upload flow from client-side encryption through server-side ciphertext storage, metadata persistence, and audit logging.

```mermaid
sequenceDiagram
    actor User
    participant Client as Client
    participant CryptoService as CryptoService
    participant WebCrypto as WebCrypto
    participant AuthorizationMiddleware as AuthorizationMiddleware
    participant FileEndpoint as FileEndpoint
    participant FileService as FileService
    participant FolderRepository as FolderRepository
    participant FileRepository as FileRepository
    participant ShareRepository as ShareRepository
    participant AuditLogRepository as AuditLogRepository
    participant MinIO as MinIO

    User->>Client: Select file
    Client->>CryptoService: Build encrypted upload
    CryptoService->>WebCrypto: Generate AES key
    CryptoService->>WebCrypto: Compute file_hash
    CryptoService->>WebCrypto: Encrypt file_name -> encrypted_file_name
    CryptoService->>WebCrypto: Encrypt file bytes
    CryptoService->>WebCrypto: Wrap encrypted_key with public key
    WebCrypto-->>CryptoService: Ciphertext + encrypted_key + encrypted_file_name + file_hash
    CryptoService-->>Client: Upload payload ready
    Client->>AuthorizationMiddleware: POST /api/v1/files<br/>(upload file)
    AuthorizationMiddleware->>FileEndpoint: Authorized request
    FileEndpoint->>FileService: Store encrypted upload
    FileService->>FolderRepository: Check folder_id
    FolderRepository-->>FileService: Folder accepted or root upload selected
    FileService->>MinIO: Store object_name
    MinIO-->>FileService: Object stored
    FileService->>FileRepository: Create file<br/>(encrypted_file_name, object_name, file_hash)
    FileRepository-->>FileService: File stored
    FileService->>ShareRepository: Create share<br/>(encrypted_key)
    ShareRepository-->>FileService: Share stored
    FileService->>AuditLogRepository: Create audit log
    AuditLogRepository-->>FileService: Audit stored
    FileService-->>FileEndpoint: Upload complete
    FileEndpoint-->>Client: Upload succeeded
```
