package main

import (
	"context"
	"log"
	"msg_streams/internal/nats"
	"msg_streams/internal/server"
	"os"
	"strings"
)

func main() {
	subject := os.Getenv("NATS_SUBJECT")
	if subject == "" {
		subject = "messages.*"
	}
	natsURL := os.Getenv("NATS_URL")
	serverPort := os.Getenv("PORT")
	
	natsCli := nats.New(natsURL)
	natsCli.Init()

	ctx := context.Background()
	if err := natsCli.CreateJetStream(ctx,
		strings.TrimSuffix(subject, ".*"),
		subject,
	); err != nil {
		log.Fatal(err)
	}

	err := natsCli.ConsumerJetStream().Subscribe(ctx, strings.TrimSuffix(subject, ".*"))
	if err != nil {
		log.Fatal(err)
	}

	wsServer := server.New(
		serverPort,
		strings.TrimSuffix(subject, ".*"),
		natsCli,
	)

	wsServer.Start()
}
