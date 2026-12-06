package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
)


type Handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		db: db,
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(data)
}

func readJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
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