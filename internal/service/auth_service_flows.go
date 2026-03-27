package service

import (
	"context"
	"errors"

	"github.com/SebbieMzingKe/alwrite-backend/internal/auth"
	"github.com/SebbieMzingKe/alwrite-backend/internal/model"
)

func (s *AuthService) GoogleCallback(ctx context.Context, code, clientType, ip, ua string) (string, *model.User, error) {
	oauthToken, err := s.google.ExchangeCode(ctx, code)
	if err != nil {
		return "", nil, errors.New("google exchange failed")
	}

	email, name, picture, err := s.google.UserInfo(ctx, &oauthToken)

	if err != nil {
		return "", nil, errors.New("google user info failed")
	}

	user, err := s.users.UpsertoAuthUser(ctx, email, name, picture)
	if err != nil {
		return "", nil, err
	}

	token, err := s.CreateSession(ctx, user.UserID, clientType, ip, ua)

	return token, user, err
}

func (s *AuthService) VerifyEmail(ctx context.Context, code string) error {
	userID, evID, err := s.evRepo.FindUserIDByValidCode(ctx, code, "verify")

	if err != nil {
		return errors.New("invalid or expired code")
	}

	if err := s.users.MarkVerified(ctx, userID); err != nil {
		return err
	}

	return s.evRepo.MarkUsed(ctx, evID)
}

func (s *AuthService) ResendVerification(ctx context.Context, email string) error {
	user, _, err := s.users.FindByEmail(ctx, email)

	if err != nil || user.IsVerified {
		return nil
	}
	_ = s.evRepo.InvalidateAll(ctx, user.UserID, "verify")
	return s.sendVerification(ctx, user)
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, _, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return nil
	}

	code, err := auth.GenerateOTPCode()
	if err != nil {
		return err
	}

	_ = s.evRepo.InvalidateAll(ctx, user.UserID, "reset")
	if err := s.evRepo.Create(ctx, user.UserID, code, "reset", auth.CodeExpiry()); err != nil {
		return err
	}

	return s.email.SendPasswordReset(user.Email, user.Name, code)
}

func (s *AuthService) ResetPassword(ctx context.Context, code, newPassword string) error {
	userID, evID, err := s.evRepo.FindUserIDByValidCode(ctx, code, "reset")

	if err != nil {
		return errors.New("invalid or expired code")
	}

	hash, err := auth.HashPassword(newPassword)

	if err != nil {
		return err
	}
	
	if err := s.users.UpdatePassword(ctx, userID, hash); err != nil {
		return err
	}

	if err := s.evRepo.MarkUsed(ctx, evID); err != nil {
		return err
	}
	return s.users.RevokeAllSessions(ctx, userID)
}
