package repository

import (
	"context"
	"log/slog"
	"tipsytracker-api/db"
	"tipsytracker-api/models"
)

func CreateNewEvent(ctx context.Context, event models.Event) error {
	addEventQuery := `
		INSERT INTO 
		events (host_email, name, start_time, end_time, invite_code, is_active) 
		values ($1, $2, $3, $4, $5, $6)
	`

	slog.Info("Event Host: " + event.HostEmail)
	slog.Info("Event Name: " + event.EventName)
	slog.Info("Event StartTime: " + event.StartTime)
	slog.Info("Event EndTime: " + event.EndTime)
	slog.Info("Event InviteCode: " + event.InviteCode)
	slog.Info("Event IsActive: ", slog.Bool("IsActive", event.IsActive))

	_, err := db.DB.Exec(ctx, addEventQuery, event.HostEmail, event.EventName, event.StartTime, event.EndTime, event.InviteCode, event.IsActive)

	if err != nil {
		return err
	}

	return nil
}
