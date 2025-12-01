package websocket

import (
	"bytes"
	"encoding/json"
	"fmt"
	"msg_streams/pkg/types"
	"net/http"
)

func Login(hostURL, userID string) (token string, err error) {
	loginReq := types.LoginRequest{UserID: userID}
	reqData, err := json.Marshal(loginReq)
	if err != nil {
		return "", err
	}
	
	if hostURL == "" {
		hostURL = defaultHost
	}

	url := fmt.Sprintf("http://%s/login", hostURL)
	resp, err := http.Post(url, "application/json", bytes.NewReader(reqData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var loginResp types.LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return "", err
	}

	return loginResp.Token, nil
}
