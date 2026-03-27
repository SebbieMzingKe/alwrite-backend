package handler

import (
	"net/http"
	"time"

	"github.com/SebbieMzingKe/alwrite-backend/internal/auth"
	"github.com/SebbieMzingKe/alwrite-backend/internal/config"
	"github.com/SebbieMzingKe/alwrite-backend/internal/middleware"
	"github.com/SebbieMzingKe/alwrite-backend/internal/repository"
	"github.com/SebbieMzingKe/alwrite-backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(pool *pgxpool.Pool, cfg *config.Config) http.Handler {
	userRepo := repository.NewUserRepo(pool)
	evRepo := repository.NewEmailVerificationRepo(pool)

	googleOIDC := auth.NewGoogleOIDC(cfg.GoogleClientID, cfg.GoogleSecret, cfg.GoogleRedirect)
	emailSvc := service.NewEmailService(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass)

	authSvc := service.NewAuthService(userRepo, evRepo, emailSvc, googleOIDC, cfg)

	authH := NewAuthHandler(authSvc, cfg)

	rl := middleware.NewRateLimiter(100, time.Minute)
	// authMW := middleware.Auth(userRepo)
	// optAuth := middleware.OptionalAuth(userRepo)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/auth/register", authH.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authH.Login)
	mux.HandleFunc("POST /api/v1/auth/logout", authH.Logout)
	mux.HandleFunc("POST /api/v1/auth/google", authH.GoogleRedirect)
	mux.HandleFunc("POST /api/v1/auth/google/callback", authH.GoogleCallback)
	mux.HandleFunc("POST /api/v1/auth/verify-email", authH.VerifyEmail)
	mux.HandleFunc("POST /api/v1/auth/resend-code", authH.ResendCode)
	mux.HandleFunc("POST /api/v1/auth/forgot-password", authH.ForgotPassword)
	mux.HandleFunc("POST /api/v1/auth/reset-password", authH.ResetPassword)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		middleware.WriteJSON(w, http.StatusOK, map[string]string {"status": "ok"})
	})

	return middleware.Logger(middleware.CORS(middleware.JSON(rl.Middleware(mux))))
}
