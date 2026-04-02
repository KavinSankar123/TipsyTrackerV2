package models

type Event struct {
	HostEmail  string `json:"email"`
	EventName  string `json:"event_name"`
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
	InviteCode string `json:"invite_code"`
	IsActive   bool   `json:"is_active"`
}

type EventParticipant struct {
}
