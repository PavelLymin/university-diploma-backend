package postgressession

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrPoolRequired = errors.New("postgres pool is required")

type SessionRepository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) (*SessionRepository, error) {
	if pool == nil {
		return nil, ErrPoolRequired
	}

	return &SessionRepository{
		pool: pool,
	}, nil
}

func (r *SessionRepository) CreateSession(
	ctx context.Context,
	session *domain.Session,
	token *domain.RefreshToken,
) error {
	if session == nil {
		return domain.ErrSessionRequired
	}
	if token == nil {
		return domain.ErrRefreshTokenRequired
	}
	if session.ID != token.SessionID {
		return domain.ErrInvalidRefreshTokenState
	}
	if token.ExpiresAt.After(session.ExpiresAt) {
		return domain.ErrRefreshTokenExceedsSessionExpiry
	}

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			ctx,
			`INSERT INTO sessions (
				id,
				user_id,
				created_at,
				expires_at,
				revoked_at,
				last_used_at
			)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			session.ID,
			session.UserID,
			session.CreatedAt,
			session.ExpiresAt,
			session.RevokedAt,
			session.LastUsedAt,
		)
		if err != nil {
			return fmt.Errorf("insert session: %w", err)
		}
		_, err = tx.Exec(
			ctx,
			`INSERT INTO refresh_tokens (
				id,
				session_id,
				token_hash,
				created_at,
				expires_at,
				revoked_at,
				consumed_at,
				replaced_by_id
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			token.ID,
			token.SessionID,
			token.TokenHash,
			token.CreatedAt,
			token.ExpiresAt,
			token.RevokedAt,
			token.ConsumedAt,
			token.ReplacedByID,
		)
		if err != nil {
			return fmt.Errorf("insert refresh token: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("create session transaction: %w", err)
	}
	return nil
}

func (r *SessionRepository) GetRefreshTokenWithSession(
	ctx context.Context,
	tokenHash []byte,
) (*domain.RefreshToken, *domain.Session, error) {
	row := r.pool.QueryRow(
		ctx,
		`SELECT
			r.id,
			r.session_id,
			r.token_hash,
			r.created_at,
			r.expires_at,
			r.revoked_at,
			r.consumed_at,
			r.replaced_by_id,
			s.id,
			s.user_id,
			s.created_at,
			s.expires_at,
			s.revoked_at,
			s.last_used_at
		FROM refresh_tokens r
		JOIN sessions s ON r.session_id = s.id
		WHERE r.token_hash = $1`,
		tokenHash,
	)

	var token domain.RefreshToken
	var session domain.Session
	if err := scanTokenAndSession(row, &token, &session); err != nil {
		return nil, nil, err
	}

	return &token, &session, nil
}

func (r *SessionRepository) GetSession(
	ctx context.Context,
	sessionID uuid.UUID,
) (*domain.Session, error) {
	row := r.pool.QueryRow(
		ctx,
		`SELECT
			s.id,
			s.user_id,
			s.created_at,
			s.expires_at,
			s.revoked_at,
			s.last_used_at
		FROM sessions s
		WHERE s.id = $1`,
		sessionID,
	)
	var session domain.Session
	if err := row.Scan(
		&session.ID,
		&session.UserID,
		&session.CreatedAt,
		&session.ExpiresAt,
		&session.RevokedAt,
		&session.LastUsedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf(
				"get session: %w",
				domain.ErrSessionNotFound,
			)
		}

		return nil, fmt.Errorf("get session: %w", err)
	}
	return &session, nil
}

func (r *SessionRepository) RotateRefreshToken(
	ctx context.Context,
	currentTokenID uuid.UUID,
	replacement *domain.RefreshToken,
	now time.Time,
) error {
	if replacement == nil {
		return domain.ErrRefreshTokenRequired
	}
	if currentTokenID == replacement.ID {
		return domain.ErrInvalidReplacementTokenID
	}
	now = now.UTC()

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		row := tx.QueryRow(
			ctx,
			`SELECT 
				r.id,
				r.session_id,
				r.token_hash,
				r.created_at,
				r.expires_at,
				r.revoked_at,
				r.consumed_at,
				r.replaced_by_id,
				s.id,
				s.user_id,
				s.created_at,
				s.expires_at,
				s.revoked_at,
				s.last_used_at
			FROM refresh_tokens r
			JOIN sessions s on s.id = r.session_id
			WHERE r.id = $1
			FOR NO KEY UPDATE OF r, s`,
			currentTokenID,
		)

		var token domain.RefreshToken
		var session domain.Session
		if err := scanTokenAndSession(row, &token, &session); err != nil {
			return err
		}

		if err := session.Use(now); err != nil {
			return err
		}
		if err := token.CanUse(now); err != nil {
			return err
		}
		if replacement.SessionID != session.ID {
			return domain.ErrRefreshTokenSessionMismatch
		}
		if replacement.ExpiresAt.After(session.ExpiresAt) {
			return domain.ErrRefreshTokenExceedsSessionExpiry
		}

		tag, err := tx.Exec(
			ctx,
			`UPDATE refresh_tokens
			SET consumed_at = $1,
			replaced_by_id = $2
			WHERE id = $3
				AND consumed_at IS NULL
				AND revoked_at IS NULL`,
			now,
			replacement.ID,
			currentTokenID,
		)
		if err != nil {
			return fmt.Errorf("consume refresh token: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrRefreshTokenNotFound
		}
		_, err = tx.Exec(
			ctx,
			`INSERT INTO refresh_tokens (
				id,
				session_id,
				token_hash,
				created_at,
				expires_at,
				revoked_at,
				consumed_at,
				replaced_by_id
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			replacement.ID,
			replacement.SessionID,
			replacement.TokenHash,
			replacement.CreatedAt,
			replacement.ExpiresAt,
			replacement.RevokedAt,
			replacement.ConsumedAt,
			replacement.ReplacedByID,
		)
		if err != nil {
			return fmt.Errorf("insert replacement refresh token: %w", err)
		}

		tag, err = tx.Exec(
			ctx,
			`UPDATE sessions
			SET last_used_at = $1
			WHERE id = $2`,
			session.LastUsedAt,
			session.ID,
		)
		if err != nil {
			return fmt.Errorf("update session last_used_at: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrSessionNotFound
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("rotate refresh token transaction: %w", err)
	}

	return nil
}

func (r *SessionRepository) RevokeSession(
	ctx context.Context,
	id uuid.UUID,
	revokedAt time.Time,
) error {
	revokedAt = revokedAt.UTC()

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		row := tx.QueryRow(
			ctx,
			`SELECT 
				s.id,
				s.user_id,
				s.created_at,
				s.expires_at,
				s.revoked_at,
				s.last_used_at
			FROM sessions s
			WHERE s.id = $1
			FOR NO KEY UPDATE OF s`,
			id,
		)

		var session domain.Session
		if err := row.Scan(
			&session.ID,
			&session.UserID,
			&session.CreatedAt,
			&session.ExpiresAt,
			&session.RevokedAt,
			&session.LastUsedAt,
		); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("scan session: %w", domain.ErrSessionNotFound)
			}
			return fmt.Errorf("scan session: %w", err)
		}

		if err := session.Revoke(revokedAt); err != nil {
			return err
		}

		tag, err := tx.Exec(ctx,
			`UPDATE sessions
			SET revoked_at = $1
			WHERE id = $2`,
			session.RevokedAt, id,
		)
		if err != nil {
			return fmt.Errorf("update session revoked_at: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrSessionNotFound
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("revoke session transaction: %w", err)
	}

	return nil
}

func scanTokenAndSession(
	row pgx.Row,
	token *domain.RefreshToken,
	session *domain.Session,
) error {
	if err := row.Scan(
		&token.ID,
		&token.SessionID,
		&token.TokenHash,
		&token.CreatedAt,
		&token.ExpiresAt,
		&token.RevokedAt,
		&token.ConsumedAt,
		&token.ReplacedByID,
		&session.ID,
		&session.UserID,
		&session.CreatedAt,
		&session.ExpiresAt,
		&session.RevokedAt,
		&session.LastUsedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf(
				"scan refresh token with session: %w",
				domain.ErrRefreshTokenNotFound,
			)
		}
		return fmt.Errorf("scan refresh token with session: %w", err)
	}
	return nil
}
