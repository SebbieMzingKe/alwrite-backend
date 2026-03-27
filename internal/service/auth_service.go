package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SebbieMzingKe/alwrite-backend/internal/auth"
	"github.com/SebbieMzingKe/alwrite-backend/internal/config"
	"github.com/SebbieMzingKe/alwrite-backend/internal/model"
	"github.com/SebbieMzingKe/alwrite-backend/internal/repository"
)

type AuthService struct {
	users  *repository.UserRepo
	evRepo *repository.EmailVerificationRepo
	email  *EmailService
	google *auth.GoogleOIDC
	cfg    *config.Config
}

func NewAuthService(users *repository.UserRepo, ev *repository.EmailVerificationRepo,
	email *EmailService, google *auth.GoogleOIDC, cfg *config.Config) *AuthService {
	return &AuthService{users: users, evRepo: ev, email: email, google: google, cfg: cfg}
}

func (s *AuthService) Register(ctx context.Context, name, email, password, role string) (*model.User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user, err := s.users.Create(ctx, name, email, hash, role)

	if err != nil {
		return nil, fmt.Errorf("register :w", err)
	}

	_ = s.sendVerification(ctx, user)
	return user, nil

}

func (s *AuthService) Login(ctx context.Context, email, password, clientType, ip, ua string) (string, *model.User, error) {
	user, hash, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return "", nil,errors.New("invalid credentials")
	}

	if !auth.CheckPassword(hash, password) {
		return "", nil, errors.New("invalid credentials")
	}

	token, err := s.CreateSession(ctx, user.UserID, clientType, ip, ua)

	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *AuthService) Logout(ctx context.Context, tokenHash string) error {
	return s.users.RevokeSession(ctx, tokenHash)
}

func (s *AuthService) GoogleAuthURL(state string) string {
	return s.google.AuthURL(state)
}


func (s *AuthService) CreateSession(ctx context.Context, userID, clientType, ip, ua string) (string, error) {
	raw, hashed, err := auth.GenerateToken()
	if err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(s.cfg.TokenTTL)
	_, err = s.users.Session.Create(ctx, userID, hashed, clientType, ip, ua, expiresAt)

	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	return raw, nil
}


func (s *AuthService) sendVerification(ctx context.Context, user *model.User) error {
	code, err := auth.GenerateOTPCode()
	if err != nil {
		return err
	}
	if err := s.evRepo.Create(ctx, user.UserID, code, "verify", auth.CodeExpiry()); err != nil {
		return err
	}
	return s.email.SendVerification(user.Email, user.Name, code)
}
