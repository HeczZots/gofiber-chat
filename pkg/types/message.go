package types

import (
	"context"
	"time"
)

type MSGType string

type QueueI interface {
	PublishMessage(ctx context.Context, subject string, message Message) error
}

const (
	Private   MSGType = "private"
	Broadcast MSGType = "broadcast"
)

type Message struct {
	ID        string    `json:"id"`
	Sender    string    `json:"sender"`
	Recipient string    `json:"recipient"`
	Content   string    `json:"content"`
	Type      MSGType   `json:"type"`
	Timestamp time.Time `json:"timestamp"`
}

type AuthRequest struct {
	Token string `json:"token"`
}

type AuthResponse struct {
	Success bool   `json:"success"`
	UserID  string `json:"user_id"`
	Error   string `json:"error,omitempty"`
}
