package repository

import (
	"context"
	"fmt"

	"github.com/SebbieMzingKe/alwrite-backend/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	pool    *pgxpool.Pool
	Session *SessionRepo
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool, Session: NewSessionRepo(pool)}
}

func (r *UserRepo) Create(ctx context.Context, name, email, hashPw, role string) (*model.User, error) {
	u := &model.User{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users(name, email, hash_password, role)
		VALUES($1,$2,$3,$4)
		RETURNING user_id, name, email, profile_url, role, locale, is_verified, created_at, updated_at`,
		name, email, hashPw, role).Scan(&u.UserID, &u.Name, &u.Email, &u.ProfileURL,
		&u.Role, &u.Locale, &u.IsVerified, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return u, nil
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*model.User, string, error) {
	u := &model.User{}
	var hashPw string

	err := r.pool.QueryRow(ctx, `
		SELECT user_id, name, email, COALESCE(hash_password,''), COALESCE(profile_url,''),
		role, locale, is_verified, created_at, updated_at
		FROM users WHERE email=$1`, email).Scan(
		&u.UserID, &u.Name, &u.Email, &hashPw, &u.ProfileURL,
		&u.Role, &u.Locale, &u.IsVerified, &u.CreatedAt, &u.UpdatedAt,
	)

	if err != nil {
		return nil, "", fmt.Errorf("find by email: %w", err)
	}
	return u, hashPw, nil
}

func (r *UserRepo) FindByID(ctx context.Context, id string) (*model.User, error) {
	u := &model.User{}
	err := r.pool.QueryRow(ctx, `
	SELECT user_id, name, email, profile_url, role, locale, is_verified, created_at, updated_at
		FROM users WHERE user_id=$1`, id).Scan(
		&u.UserID, &u.Name, &u.Email, &u.ProfileURL,
		&u.Role, &u.Locale, &u.IsVerified, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	return u, nil
}

func (r *UserRepo) MarkVerified(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET is_verified=TRUE, updated_at=NOW() WHERE user_id=$1`, userID)
	return err
}

func (r *UserRepo) UpdatePassword(ctx context.Context, userID, hashPw string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET hash_password=$1, updated_at=NOW() WHERE user_id=$2`, hashPw, userID)
	return err
}

func (r *UserRepo) UpsertoAuthUser(ctx context.Context, email, name, picture string) (*model.User, error) {
	u := &model.User{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users(name, email, profile_url, is_verified, role)
		VALUES($1,$2,$3,TRUE,'reader')
		ON CONFLICT(email) DO UPDATE
		SET name=EXCLUDED.name, profile_url=EXCLUDED.profile_url, updated_at=NOW()
		RETURNING user_id, name, email, profile_url, role, locale, is_verified, created_at, updated_at`, name, email, picture).Scan(
		&u.UserID, &u.Name, &u.Email, &u.ProfileURL,
		&u.Role, &u.Locale, &u.IsVerified, &u.CreatedAt, &u.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("upsert oauth user: %w", err)
	}

	return u, nil
}

func (r *UserRepo) FindSession(ctx context.Context, tokenHash string) (*model.Session, error) {
	return r.Session.FindByTokenHash(ctx, tokenHash)
}

func (r *UserRepo) RevokeSession(ctx context.Context, tokenHash string) error {
	return r.Session.Revoke(ctx, tokenHash)
}

func (r *UserRepo) RevokeAllSessions(ctx context.Context, userID string) error {
	return r.Session.RevokeAll(ctx, userID)
}
