-- Enable pgcrypto for gen_random_uuid() compatibility on PostgreSQL
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Users table (backward-compatible superset of legacy users schema)
CREATE TABLE IF NOT EXISTS users (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    username   VARCHAR(100) NOT NULL,
    name       VARCHAR(150) NULL,
    email      VARCHAR(255) NULL,
    password   VARCHAR(255) NOT NULL,
    pin        VARCHAR(255) NULL,
    status     VARCHAR(50)  NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ  NULL,

    CONSTRAINT chk_users_status CHECK (status IN ('ACTIVE', 'INACTIVE', 'SUSPENDED'))
);

-- Partial unique indexes allow reusing username/email after soft delete
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_username
    ON users(username)
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email
    ON users(email)
    WHERE email IS NOT NULL AND deleted_at IS NULL;

-- Query & soft-delete indexes
CREATE INDEX IF NOT EXISTS idx_users_status
    ON users(status)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_users_deleted_at
    ON users(deleted_at);
