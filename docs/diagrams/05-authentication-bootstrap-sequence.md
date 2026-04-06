# Authentication Bootstrap Sequence Diagram

This diagram shows how login restores both authenticated session state and the client-side cryptographic keys needed for protected file operations.

```mermaid
sequenceDiagram
    actor User
    participant Client as Client
    participant AuthEndpoint as AuthEndpoint
    participant AuthenticationService as AuthenticationService
    participant TokenService as TokenService
    participant KeyService as KeyService
    participant WebCrypto as WebCrypto
    participant SessionState as SessionState

    User->>Client: Enter credentials
    Client->>AuthEndpoint: POST /api/v1/auth/login<br/>(sign in)
    AuthEndpoint->>AuthenticationService: Authenticate user
    AuthenticationService->>TokenService: Issue tokens
    TokenService-->>AuthenticationService: Signed tokens
    AuthenticationService-->>AuthEndpoint: Cookies [HttpOnly] + public_key + encrypted_private_key
    AuthEndpoint-->>Client: Login response
    Client->>KeyService: Recover encrypted_private_key
    KeyService->>WebCrypto: Derive key and decrypt private key
    KeyService->>WebCrypto: Import public_key
    WebCrypto-->>KeyService: Client keys ready
    KeyService-->>Client: Keys restored in client memory
    Client->>AuthEndpoint: GET /api/v1/auth/me<br/>(restore session)
    AuthEndpoint-->>Client: Authenticated user payload
    Client->>SessionState: Load authenticated user
    SessionState-->>Client: Session restored
```
