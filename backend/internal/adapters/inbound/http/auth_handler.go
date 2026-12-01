package httpadapter

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"image-processing-service/internal/domain"
	"image-processing-service/internal/ports"
)

type AuthHandler struct {
	auth ports.AuthUseCase
}

func NewAuthHandler(auth ports.AuthUseCase) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	token, err := h.auth.Register(
		r.Context(),
		req.Username,
		req.Password,
	)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			http.Error(w, "invalid input", http.StatusBadRequest)

		case errors.Is(err, domain.ErrUsernameExists):
			http.Error(w, "username already exists", http.StatusConflict)

		default:
			slog.Error("registration failed", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"access_token": token,
	})
}

func (h *AuthHandler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	token, err := h.auth.Login(
		r.Context(),
		req.Username,
		req.Password,
	)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			http.Error(w, "invalid input", http.StatusBadRequest)

		case errors.Is(err, domain.ErrInvalidCredentials):
			http.Error(w, "invalid credentials", http.StatusUnauthorized)

		default:
			slog.Error("login failed", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"access_token": token,
	})
}
