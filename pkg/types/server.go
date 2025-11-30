package types

type LoginRequest struct {
	UserID string `json:"user_id"`
}

type LoginResponse struct {
	Token  string `json:"token"`
	UserID string `json:"user_id"`
}