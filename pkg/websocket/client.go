package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"msg_streams/pkg/types"

	"github.com/gorilla/websocket"
)

const defaultHost = "localhost:8081"

type Client struct {
	conn     *websocket.Conn
	userID   string
	token    string
	messages chan types.Message
	ctx      context.Context
}

func NewClient(userID, token string) *Client {
	return &Client{
		userID:   userID,
		token:    token,
		messages: make(chan types.Message, 100),
	}
}

func (c *Client) Connect(ctx context.Context) error {
	host := defaultHost
	if hostEnv := os.Getenv("SERVER_URL"); hostEnv != "" {
		host = strings.TrimPrefix(hostEnv, "ws://")
		host = strings.TrimSuffix(host, "/ws")
	}
	u := url.URL{Scheme: "ws", Host: host, Path: "/ws"}
	log.Printf("Connecting to %s", u.String())
	dialer := websocket.DefaultDialer

	conn, _, err := dialer.Dial(u.String(), map[string][]string{
		"Authorization": {"Bearer " + c.token},
	})
	if err != nil {
		return err
	}

	c.conn = conn
	go c.readMessages(ctx)
	return nil
}

func (c *Client) SendMessage(recipient, content string, msgType types.MSGType) error {
	message := types.Message{
		Sender:    c.userID,
		Recipient: recipient,
		Content:   content,
		Type:      msgType,
		Timestamp: time.Now(),
	}

	return c.conn.WriteJSON(message)
}

func (c *Client) ReceiveMessage(ctx context.Context) (types.Message, bool) {
	select {
	case <-ctx.Done():
		return types.Message{}, false
	case msg := <-c.messages:
		return msg, true
	}
}

func (c *Client) readMessages(ctx context.Context) {
	defer c.conn.Close()

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			log.Printf("Read error: %v", err)
			break
		}
		var message types.Message
		if err := json.Unmarshal(data, &message); err != nil {
			log.Printf("Failed to unmarshal message: %v", err)
			continue
		}

		select {
		case c.messages <- message:
		default:
			log.Printf("Message channel full, dropping message")
		}
	}
}

func (c *Client) Close() {
	c.conn.Close()
}

func (c *Client) IsConnected() bool {
	return c.conn != nil
}
