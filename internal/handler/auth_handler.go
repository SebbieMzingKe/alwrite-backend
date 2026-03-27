package handler

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/SebbieMzingKe/alwrite-backend/internal/config"
	"github.com/SebbieMzingKe/alwrite-backend/internal/middleware"
	"github.com/SebbieMzingKe/alwrite-backend/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
	cfg *config.Config
}

func NewAuthHandler(svc *service.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{svc: svc, cfg: cfg}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Role == "" {
		req.Role = "reader"
	}

	user, err := h.svc.Register(r.Context(), req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		middleware.WriteError(w, http.StatusConflict, err.Error())
		return
	}
	middleware.WriteJSON(w, http.StatusCreated, map[string]any{
		"user":    user,
		"message": "verification code sent to your email",
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ct := detectClientType(r)
	token, user, err := h.svc.Login(r.Context(), req.Email, req.Password, ct, clientIP(r), r.UserAgent())

	if err != nil {
		middleware.WriteError(w, http.StatusUnauthorized, err.Error())
		return
	}
	if ct == "web" {
		http.SetCookie(w, sessionCookie(token, h.cfg))
		middleware.WriteJSON(w, http.StatusOK, map[string]any{
			"user": user,
		})
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

func sessionCookie(token string, cfg *config.Config) *http.Cookie {
	return &http.Cookie{
		Name:     "alwrite_session",
		Value:    token,
		HttpOnly: false,
		// TODO: change to prod later.
		Secure:   cfg.Env == "development",
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		Expires:  time.Now().Add(cfg.CookieTTL),
	}
}

func detectClientType(r *http.Request) string {

	if r.Header.Get("X-Client-Type") == "mobile" {
		return "mobile"
	}

	if r.Header.Get("Authorization") != "" {
		return "mobile"
	}
	return "web"
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return strings.SplitN(fwd, ",", 2)[0]
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	tokenHash := middleware.TokenHashFrom(r.Context())
	_ = h.svc.Logout(r.Context(), tokenHash)
	http.SetCookie(w, &http.Cookie{Name: "alwrite_session", MaxAge: -1, Path: "/"})
	middleware.WriteJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func (h *AuthHandler) GoogleRedirect(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	if state == "" {
		state = "alwrite"
	}
	http.Redirect(w, r, h.svc.GoogleAuthURL(state), http.StatusTemporaryRedirect)
}

func (h *AuthHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	ct := detectClientType(r)
	token, user, err := h.svc.GoogleCallback(r.Context(), code, ct, clientIP(r), r.UserAgent())

	if err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "google auth failed")
		return
	}

	if ct == "web" {
		http.SetCookie(w, sessionCookie(token, h.cfg))
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
}
