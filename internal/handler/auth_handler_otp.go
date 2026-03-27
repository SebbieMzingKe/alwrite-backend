package handler

import (
	"encoding/json"
	"net/http"

	"github.com/SebbieMzingKe/alwrite-backend/internal/middleware"
)

func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid body")
		return
	}

	if err := h.svc.VerifyEmail(r.Context(), req.Code); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]string{"mesage": "email verified"})
}

func (h *AuthHandler) ResendCode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid body")
		return
	}
	_ = h.svc.ResendVerification(r.Context(), req.Email)
	middleware.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "if the email you supplied exists, a new code has been sent",
	})
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid body")
		return
	}
	_ = h.svc.ForgotPassword(r.Context(), req.Email)
	middleware.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "if the email you supplied exists, a reset code has been sent",
	})
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code        string `json:"email"`
		NewPassword string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := h.svc.ResetPassword(r.Context(), req.Code, req.NewPassword); err != nil {
		middleware.WriteJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]string{"message": "password reset successful"})
}
