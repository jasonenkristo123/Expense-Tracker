package handler

import (
	"errors"
	"gofund/internal/domain"
	"log"
	"net/http"
)


func handleServiceError(w http.ResponseWriter, err error) {
	switch {
		case errors.Is(err, domain.ErrInvalidInput),
			errors.Is(err, domain.ErrTransactionType),
			errors.Is(err, domain.ErrInsufficientBalance):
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