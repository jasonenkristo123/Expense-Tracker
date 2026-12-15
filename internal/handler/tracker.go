package handler

import (
	"gofund/internal/domain"
	"gofund/internal/service"
	"net/http"
)

type TrackerHandler struct {
	tracker *service.TrackerService
}

func NewTrackerHandler(tracker *service.TrackerService) *TrackerHandler {
	return &TrackerHandler{
		tracker: tracker,
	}
}

func (h *TrackerHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		_ = writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	var req domain.CreateTransactionRequest
	if err := readJSON(w, r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	res, err := h.tracker.CreateTransaction(r.Context(), userID, req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusCreated, res)
}

func (h *TrackerHandler) GetWalletByUserID(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		_ = writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	res, err := h.tracker.GetWalletByUserID(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, res)
}

func (h *TrackerHandler) ListTransactionsByUserID(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		_ = writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	res, err := h.tracker.ListTransactionsByUserID(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, res)
}
