package handler

import (
	"gofund/internal/domain"
	"gofund/internal/service"
	"net/http"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{
		auth: auth,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.AuthRequest
	if err := readJSON(w, r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	res, err := h.auth.Register(r.Context(), req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusCreated, res)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.AuthRequest

	if err := readJSON(w, r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})

		return
	}

	res, err := h.auth.Login(r.Context(), req)

	if err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, res)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req domain.RefreshRequest

	if err := readJSON(w, r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	res, err := h.auth.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, res)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req domain.RefreshRequest

	if err := readJSON(w, r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	if err := h.auth.Logout(r.Context(), req.RefreshToken); err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, map[string]string{
		"message": "logged out",
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())

	if !ok {
		_ = writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	user, err := h.auth.GetProfile(r.Context(), userID)

	if err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, user)
}
