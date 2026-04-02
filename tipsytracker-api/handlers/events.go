package handlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"
	"tipsytracker-api/models"
	"tipsytracker-api/repository"
)

func HandleEventCreation(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received event creation request in HandleEventCreation()")

	byteData, err := io.ReadAll(r.Body)

	if err != nil {
		slog.Error("Error trying to create event", "err", err)
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}

	var event models.Event
	err = json.Unmarshal(byteData, &event)

	if err != nil {
		slog.Error("Error trying to unmarshal event data", "err", err)
		http.Error(w, "error parsing request json", http.StatusBadRequest)
		return
	}

	// set is_active
	startTime, _ := time.Parse(time.RFC3339, event.StartTime)
	now := time.Now().UTC()

	if now.Before(startTime) {
		event.IsActive = false
	} else {
		event.IsActive = true
	}

	// insert new row into events table
	err = repository.CreateNewEvent(r.Context(), event)

	if err != nil {
		slog.Error("Error trying to create new event", "err", err)
		http.Error(w, "error trying to create new event", http.StatusBadRequest)
	}

	// write back response to frontend
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"event": map[string]any{
			"email":       event.HostEmail,
			"event_name":  event.EventName,
			"start_time":  event.StartTime,
			"end_time":    event.EndTime,
			"invite_code": event.InviteCode,
			"is_active":   event.IsActive,
		},
		"message": "Joined event successfully!",
	})
}
