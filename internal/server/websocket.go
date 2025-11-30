package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"msg_streams/internal/middleware"
	"msg_streams/pkg/types"
	"time"

	"msg_streams/pkg/wsmanager"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
)

func (s *Server) handleWebSocket(c *websocket.Conn) {
	authHeader := c.Headers("Authorization")
	if authHeader == "" {
		c.WriteMessage(websocket.TextMessage, []byte("Authorization required"))
		c.Close()
		return
	}

	claims, err := middleware.ValidateJWT(authHeader)
	if err != nil {
		c.WriteMessage(websocket.TextMessage, []byte("Invalid token"))
		c.Close()
		return
	}

	userID := claims.UserID
	log.Printf("User %s connected", userID)

	wsManager := wsmanager.GetDefaultManager()

	ctx := context.TODO()
	wsManager.AddConnection(ctx, userID, c)
	defer func() {
		wsManager.RemoveConnection(ctx, userID)
		log.Printf("User %s disconnected", userID)
	}()

	for {
		msgType, msg, err := c.ReadMessage()
		if err != nil {
			log.Printf("Read error: %v", err)
			break
		}
		fmt.Println(string(msg))
		if msgType == websocket.TextMessage {
			var message types.Message
			if err := json.Unmarshal(msg, &message); err != nil {
				log.Printf("JSON unmarshal error: %v", err)
				continue
			}

			message.ID = uuid.New().String()
			message.Sender = userID
			message.Timestamp = time.Now()
			ctxPub, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			if err := s.queue.PublishMessage(ctxPub, s.subject, message); err != nil {
				log.Printf("Failed to publish message: %v %v", err, message)
			}
			cancel()
		}
	}
}
