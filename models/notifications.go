package models

import "encoding/json"

type ClientMessage struct {
	Action  string          `json:"action"`
	Payload json.RawMessage `json:"payload"`
}

type InitPayload struct {
	UserID int `json:"user_id"`
}

type AddMessagePayload struct {
	Message string `json:"message"`
}

type GetMessagesPayload struct {
	IncludeRead bool `json:"include_read"`
}

type Notification struct {
	ID      int    `json:"id"`
	UserID  int    `json:"user_id"`
	Message string `json:"message"`
	IsRead  bool   `json:"is_read"`
}
