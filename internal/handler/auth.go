package handler

import (
	"errors"
	"gofund/internal/domain"
	"log"
	"net/http"
)

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.AuthRequest
	if err := readJSON(r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string {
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

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.AuthRequest

	if err := readJSON(r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string {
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

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req domain.RefreshRequest

	if err := readJSON(r, &req); err != nil {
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

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req domain.RefreshRequest

	if err := readJSON(r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	if err := h.auth.Logout(r.Context(), req.RefreshToken); err != nil {
		handleServiceError(w, err)
		return 
	}

	_ = writeJSON(w, http.StatusOK, map[string]string {
		"message": "logged out",
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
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

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
		case errors.Is(err, domain.ErrInvalidInput):
			_ = writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, domain.ErrUserAlreadyExists):
			_ = writeJSON(w, http.StatusConflict, map[string]string {
				"error": err.Error(),
			})
		
		case errors.Is(err, domain.ErrInvalidCredentials), errors.Is(err, domain.ErrInvalidToken):
			_ = writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, domain.ErrNotFound):
			_ = writeJSON(w, http.StatusNotFound, map[string]string{
				"error": err.Error(),
			})

		default:
			log.Printf("internal error: %v", err)
			_ = writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		
	}
}