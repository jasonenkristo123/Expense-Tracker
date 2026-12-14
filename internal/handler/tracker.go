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
	var req domain.CreateTransactionRequest

	if err := readJSON(r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	res, err := h.tracker.CreateTransaction(r.Context(), req)

	if err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusCreated, res)
}

func (h *TrackerHandler) GetWalletByUserID(w http.ResponseWriter, r *http.Request) {
	var req domain.RequestUserID

	if err := readJSON(r, &req); err != nil {
		_= writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	res, err := h.tracker.GetWalletByUserID(r.Context(), req.UserID)

	if err != nil {
		handleServiceError(w, err)
	}

	_ = writeJSON(w, http.StatusOK, res)
}

func (h *TrackerHandler) ListTransactionsByUserID(w http.ResponseWriter, r *http.Request) {
	var req domain.RequestUserID

	if err := readJSON(r, &req); err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	res, err := h.tracker.ListTransactionsByUserID(r.Context(), req.UserID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, res)
}
