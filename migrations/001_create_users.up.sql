CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    public_key TEXT NOT NULL,
    encrypted_private_key TEXT NOT NULL,
    private_key_salt TEXT NOT NULL,
    private_key_iv TEXT NOT NULL
);