package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/SebbieMzingKe/alwrite-backend/internal/auth"
	"github.com/SebbieMzingKe/alwrite-backend/internal/repository"
)

type contextKey string

const (
	CtxUserID     contextKey = "user_id"
	CtxSessionID  contextKey = "session_id"
	CtxTokenHash  contextKey = "token_hash"
	CtxClientType contextKey = "client_type"
)

func Auth(users *repository.UserRepo) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenHash := extractToken(r)
			if tokenHash == "" {
				http.Error(w, `{"error": "unauthorized"}`, http.StatusUnauthorized)
				return
			}

			sess, err := users.FindSession(r.Context(),tokenHash)

			if err != nil {
				http.Error(w, `{"error":"session invalid or expired"}`,http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), CtxUserID, sess.UserID)
			ctx = context.WithValue(ctx, CtxSessionID, sess.SessionID)
			ctx = context.WithValue(ctx, CtxTokenHash, tokenHash)
			ctx = context.WithValue(ctx, CtxClientType, sess.ClientType)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func OptionalAuth(users *repository.UserRepo) func(http.Handler) http.Handler{
	return  func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenHash := extractToken(r)
			if tokenHash != "" {
				if sess, err := users.FindSession(r.Context(), tokenHash); err == nil {
					ctx := context.WithValue(r.Context(), CtxUserID, sess.UserID)
					ctx = context.WithValue(ctx, CtxTokenHash, tokenHash)
					r = r.WithContext(ctx)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func extractToken(r *http.Request) string {
	if header := r.Header.Get("Authorization"); strings.HasPrefix(header, "Bearer ") {
		raw := strings.TrimPrefix(header, "Bearer ")
		return auth.HashToken(raw)
	}

	if cookie, err := r.Cookie("alwrite_session"); err == nil {
		return auth.HashToken(cookie.Value)
	}
	return ""
}

func UserIDFrom(ctx context.Context) string {
	v, _ := ctx.Value(CtxUserID).(string)
	return v
}

func TokenHashFrom(ctx context.Context) string {
	v, _ := ctx.Value(CtxTokenHash).(string)
	return v
}
