package handler

import (
	"database/sql"
	"net/http"
)


type HealthHandler struct {
	db *sql.DB
}

func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{
		db: db,
	}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.PingContext(r.Context()); err != nil {
		_ = writeJSON(w, http.StatusServiceUnavailable, map[string]string {
			"status": "error",
			"database": "down",
		})

		return
	}

	_ = writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"database": "up",
	})
}