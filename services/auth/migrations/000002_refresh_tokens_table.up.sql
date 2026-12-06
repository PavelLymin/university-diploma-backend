CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY,
    session_id UUID NOT NULL,
    token_hash BYTEA NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    consumed_at TIMESTAMPTZ,
    replaced_by_id UUID,

    CONSTRAINT fk_tokens_session
        FOREIGN KEY (session_id) REFERENCES sessions (id)
        ON DELETE RESTRICT,

    CONSTRAINT uq_refresh_tokens_id_session 
        UNIQUE (id, session_id),

    CONSTRAINT fk_refresh_tokens_replaced_by
        FOREIGN KEY (replaced_by_id, session_id)
        REFERENCES refresh_tokens (id, session_id)
        ON DELETE RESTRICT
        DEFERRABLE INITIALLY DEFERRED,

    CONSTRAINT chk_token_hash
        CHECK (octet_length(token_hash) = 32),

    CONSTRAINT chk_refresh_token_expiration
        CHECK (expires_at > created_at),

    CONSTRAINT chk_refresh_token_consumed
        CHECK (
            consumed_at IS NULL
            OR (
                consumed_at >= created_at
                AND consumed_at < expires_at
            )
        ),

    CONSTRAINT chk_refresh_token_revoked
        CHECK (
            revoked_at IS NULL
            OR revoked_at >= created_at
        ),

    CONSTRAINT chk_refresh_token_state
        CHECK (
            NOT(
                revoked_at IS NOT NULL 
                AND consumed_at IS NOT NULL 
            )
        ),

    CONSTRAINT chk_refresh_token_replacement
        CHECK (
            (consumed_at IS NULL) = (replaced_by_id IS NULL)
        ),

    CONSTRAINT chk_refresh_token_not_self_replaced
        CHECK (
            replaced_by_id IS NULL 
            OR replaced_by_id <> id
        )
);

CREATE INDEX idx_refresh_tokens_session_id
    ON refresh_tokens (session_id);


CREATE UNIQUE INDEX uq_refresh_tokens_active_session
    ON refresh_tokens (session_id)
    WHERE consumed_at IS NULL
      AND revoked_at IS NULL;