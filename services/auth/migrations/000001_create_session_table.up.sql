CREATE TABLE sessions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,

    CONSTRAINT chk_sessions_expiration
        CHECK (expires_at > created_at),

    CONSTRAINT chk_sessions_revoked_at
        CHECK (
            revoked_at IS NULL 
            OR revoked_at >= created_at
        ),

    CONSTRAINT chk_sessions_last_used_at
        CHECK (
            last_used_at IS NULL 
            OR last_used_at >= created_at
        )
);

CREATE INDEX idx_sessions_user_id
    ON sessions (user_id);