package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"msg_streams/pkg/types"
	"msg_streams/pkg/websocket"
	"os"
	"strings"

	"github.com/fatih/color"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <user-id>")
		os.Exit(1)
	}

	userID := os.Args[1]
	hostURL := os.Getenv("SERVER_URL")

	token, err := websocket.Login(hostURL, userID)
	if err != nil {
		log.Fatal("Login failed:", err)
	}
	ctx := context.Background()
	defer ctx.Done()

	client := websocket.NewClient(userID, token)
	if err := client.Connect(ctx, hostURL); err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer client.Close()
	printInfo(userID)

	go func() {
		for {
			msg, ok := client.ReceiveMessage(ctx)
			if !ok {
				log.Println("Connection closed")
				return
			}

			timestamp := msg.Timestamp.Format("15:04:05")
			switch msg.Type {
			case types.Broadcast:
				fmt.Printf("[%s] %s (broadcast): %s\n", timestamp, msg.Sender, msg.Content)
			case types.Private:
				fmt.Printf("[%s] %s -> %s: %s\n", timestamp, msg.Sender, msg.Recipient, msg.Content)
			}
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		input := scanner.Text()
		if input == "/quit" {
			break
		}

		if strings.HasPrefix(input, "/msg ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) < 3 {
				fmt.Println("Usage: /msg <recipient> <message>")
				continue
			}
			recipient := parts[1]
			message := parts[2]

			if err := client.SendMessage(recipient, message, types.Private); err != nil {
				fmt.Printf("Failed to send message: %v\n", err)
			}
		} else if strings.HasPrefix(input, "/broadcast ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) < 2 {
				fmt.Println("Usage: /broadcast <message>")
				continue
			}
			message := parts[1]

			if err := client.SendMessage("", message, types.Broadcast); err != nil {
				fmt.Printf("Failed to send broadcast: %v\n", err)
			}
		} else {
			fmt.Println("Unknown command. Use /msg, /broadcast, or /quit")
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Input error: %v", err)
	}
}

func printInfo(userID string) {
	green := color.New(color.FgGreen)

	green.Printf("Connected as %s.\nCommands:\n", userID)
	green.Println("  /msg <recipient> <message> - Send private message")
	green.Println("  /broadcast <message> - Send broadcast message")
	green.Println("  /quit - Exit")
	green.Println("Type your message:")
}
