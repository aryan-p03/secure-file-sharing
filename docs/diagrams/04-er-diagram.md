# Entity Relationship Diagram

This diagram shows the persisted data model for users, folders, files, shares, and audit logs in Postgres.

```mermaid
erDiagram
    USERS {
        UUID id PK
        TEXT username UK
        TEXT email UK
        TEXT password_hash
        TIMESTAMPTZ created_at
        TEXT public_key
        TEXT encrypted_private_key
        TEXT private_key_salt
        TEXT private_key_iv
    }

    FOLDERS {
        UUID id PK
        UUID owner_id FK
        UUID parent_id FK
        TEXT encrypted_folder_name
        TIMESTAMPTZ created_at
        TIMESTAMPTZ updated_at
        BOOLEAN deleted
        TIMESTAMPTZ deleted_at
    }

    FILES {
        UUID id PK
        UUID owner_id FK
        UUID folder_id FK
        TEXT encrypted_file_name
        TEXT object_name UK
        TEXT file_hash
        BIGINT size_in_bytes
        TIMESTAMPTZ created_at
        TIMESTAMPTZ updated_at
        BOOLEAN deleted
        TIMESTAMPTZ deleted_at
    }

    SHARES {
        UUID id PK
        UUID user_id FK
        UUID file_id FK
        UUID folder_id FK
        TEXT encrypted_key
        TIMESTAMPTZ shared_at
    }

    AUDIT_LOGS {
        UUID id PK
        UUID user_id FK
        UUID resource_id
        TEXT resource_type
        TEXT event
        TIMESTAMPTZ created_at
    }

    USERS ||--o{ FOLDERS : owns
    USERS ||--o{ FILES : owns
    USERS ||--o{ SHARES : receives_access
    USERS ||--o{ AUDIT_LOGS : performs
    FOLDERS ||--o{ FOLDERS : contains
    FOLDERS o|--o{ FILES : contains
    FILES o|--o{ SHARES : targets_file
    FOLDERS o|--o{ SHARES : targets_folder
```
