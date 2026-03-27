package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/SebbieMzingKe/alwrite-backend/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepo struct {
	pool *pgxpool.Pool
}

func NewSessionRepo(pool *pgxpool.Pool) *SessionRepo {
	return &SessionRepo{pool: pool}
}

func (r *SessionRepo) Create(ctx context.Context, userID, tokenHash, clientType, ip, ua string, expiresAt time.Time) (*model.Session, error) {
	s := &model.Session{}

	err := r.pool.QueryRow(ctx, `
		INSERT INTO sessions(user_id, token_hash, client_type, ip_address, user_agent, expires_at)
		VALUES($1,$2,$3,NULLIF($4,'')::inet,$5,$6)
		RETURNING session_id, user_id, token_hash, client_type, expires_at, created_at`,
userID, tokenHash, clientType, ip, ua, expiresAt).Scan(
	&s.SessionID, &s.UserID, &s.TokenHash, &s.ClientType, &s.ExpiresAt, &s.CreatedAt,
)

if err != nil {
	return nil, fmt.Errorf("create session: %w", err)
}

return s, nil
}


func (r *SessionRepo) FindByTokenHash(ctx context.Context, tokenHash string) (*model.Session, error) {
	s := &model.Session{}

	err := r.pool.QueryRow(ctx, `
		SELECT session_id, user_id, token_hash, client_type, expires_at, created_at
		FROM sessions
		WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at > NOW()`,
	tokenHash).Scan(
		&s.SessionID, &s.UserID, &s.TokenHash, &s.ClientType, &s.ExpiresAt, &s.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("find session: %w", err)
	}

	return s, nil
}

func (r *SessionRepo) Revoke(ctx context.Context, tokenHash string) error {
	_, err := r.pool.Exec(ctx, `
	UPDATE sessions SET revoked_at=NOW() WHERE token_hash=$1`, tokenHash)
	return err
}

func (r *SessionRepo) RevokeAll(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
	UPDATE sessions SET revoked_at=NOW() WHERE user_id=$1 AND revoked_at IS NULL`, userID)

	return err
}