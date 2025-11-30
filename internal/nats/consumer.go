package nats

import (
	"context"
	"encoding/json"
	"log"

	"msg_streams/pkg/types"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type natsPlainConsumer struct {
	cli *natsCli
}

type natsJetStreamConsumer struct {
	cli *natsCli
	sub *nats.Subscription
}

func (n *natsCli) Consumer() types.CunsumerI {
	return &natsPlainConsumer{cli: n}
}

func (n *natsCli) ConsumerJetStream() types.CunsumerI {
	return &natsJetStreamConsumer{cli: n}
}

func (nc *natsJetStreamConsumer) Subscribe(ctx context.Context, subject string) error {
	js := nc.cli.js
	c, err := js.CreateOrUpdateConsumer(ctx, subject, jetstream.ConsumerConfig{
		Durable:   "CONS",
		AckPolicy: jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return err
	}
	log.Printf("NATS jetstream consumer upgraded to %s\n", nc.cli.conn.ConnectedUrl())
	callback := func(msg jetstream.Msg) {
		msg.Ack()
		nc.cli.handlerfunc(&nats.Msg{Data: msg.Data()})
	}
	_, err = c.Consume(callback)
	if err != nil {
		return err
	}
	log.Printf("NATS consumer subscribed to %s\n", subject)
	return nil
}

func (c *natsPlainConsumer) Subscribe(ctx context.Context, subject string) error {
	log.Printf("NATS consumer connected to %s\n", c.cli.conn.ConnectedUrl())
	log.Printf("consumer subscribed to %s\n", subject)

	sub, err := c.cli.conn.SubscribeSync(subject)
	if err != nil {
		return err
	}
	defer func() { _ = sub.Unsubscribe() }()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			msg, err := sub.NextMsgWithContext(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return err
			}

			go c.cli.handlerfunc(msg)
		}
	}
}

func (n *natsCli) handlerfunc(msg *nats.Msg) {
	var message types.Message
	if err := json.Unmarshal(msg.Data, &message); err != nil {
		log.Printf("Failed to unmarshal message: %v", err)
		return
	}

	log.Printf("Received message from %s to %s", message.Sender, message.Recipient)
	ctx := context.TODO()
	switch message.Type {
	case types.Broadcast:
		data, _ := json.Marshal(message)
		n.ws.BroadcastToAll(ctx, data)
	case types.Private:
		data, _ := json.Marshal(message)
		if err := n.ws.BroadcastToUser(ctx, message.Recipient, data); err != nil {
			log.Printf("Failed to send message to user %s: %v", message.Recipient, err)
		}
	default:
		log.Printf("Unknown message type: %s", message.Type)
	}
}
