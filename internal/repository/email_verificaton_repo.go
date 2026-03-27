package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EmailVerificationRepo struct {
	pool *pgxpool.Pool
}

func NewEmailVerificationRepo(pool *pgxpool.Pool) *EmailVerificationRepo {
	return &EmailVerificationRepo{pool: pool}
}

func (r *EmailVerificationRepo) Create(ctx context.Context, userID, code, kind string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
	INSERT INTO email_verifications(user_id, code, kind, expires_at)
	VALUES($1,$2,$3,$4)`, userID, code, kind, expiresAt)
	
	if err != nil {
		return fmt.Errorf("create email verification: %w", err)
	}

	return nil
}

func (r *EmailVerificationRepo) MarkUsed(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE email_verifications SET used_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *EmailVerificationRepo) InvalidateAll(ctx context.Context, userID, kind string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE email_verifications SET used_at=NOW()
		WHERE user_id=$1 AND kind=$2 AND used_at IS NULL
	`, userID, kind)
	return err
}

func (r *EmailVerificationRepo) FindUserIDByValidCode(ctx context.Context, code, kind string) (string, string, error) {
	var userID, id string
	err := r.pool.QueryRow(ctx, `
	SELECT user_id, id FROM email_verifications
	WHERE code=$1 AND kind=$2 AND used_at IS NULL AND expires_at > NOW()
	ORDER BY created_at DESC LIMIT 1`, code, kind).Scan(&userID, &id)

	if err != nil {
		return "", "", fmt.Errorf("find user by code: %w", err)
	}

	return userID, id, nil
}