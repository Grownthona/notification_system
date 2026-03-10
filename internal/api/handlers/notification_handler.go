package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"catena/notification-system/internal/domain"

	"github.com/google/uuid"
)

func CreateNotificationHandler(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req domain.CreateNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Basic validation
	if req.Type == "" || req.Recipient == "" || req.Message == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	id := uuid.New().String()

	query := `
		INSERT INTO notifications
		(id, type, recipient, subject, message, status, retry_count, created_at)
		VALUES (?, ?, ?, ?, ?, 'pending', 0, ?)
	`

	_, err := db.Exec(
		query,
		id,
		req.Type,
		req.Recipient,
		req.Subject,
		req.Message,
		time.Now(),
	)

	if err != nil {
		http.Error(w, "Failed to create notification", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"id":     id,
		"status": "pending",
	})
}
