package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"msg_streams/pkg/types"
	models "msg_streams/pkg/types"
	"msg_streams/pkg/wsmanager"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

var useJetStream bool
var defaultNATSURL = "nats://localhost:4222"

type natsCli struct {
	ws      wsmanager.ManagerI
	s       jetstream.Stream
	js      jetstream.JetStream
	conn    *nats.Conn
	natsURL string
}

func New(natsUrl string) *natsCli {
	if natsUrl == "" {
		natsUrl = defaultNATSURL
	}
	n := &natsCli{
		ws:      wsmanager.GetDefaultManager(),
		natsURL: natsUrl,
	}

	return n
}

func (n *natsCli) Init() {
	var err error
	for range 5 {
		n.conn, err = nats.Connect(n.natsURL)
		if err == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if err != nil {
		log.Fatal(fmt.Errorf("fatal"))
	}
	log.Printf("connected to NATS server")

	n.js, err = jetstream.New(n.conn)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("NATS JetStream initialized successfully")
}

func (n *natsCli) CreateJetStream(ctx context.Context, name, subject string) error {
	s, err := n.js.CreateStream(ctx, jetstream.StreamConfig{
		Name: name,
		Subjects: []string{
			subject,
		},
	})
	if err != nil {
		return err
	}
	n.s = s
	log.Printf("JetStream created: %s:%s", name, subject)
	return nil
}

func (n *natsCli) PublishMessage(ctx context.Context, subject string, message models.Message) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	topic := subject
	subject = fmt.Sprintf("%s.%s", topic, message.Recipient)
	if message.Type == models.Broadcast {
		subject = fmt.Sprintf("%s.%s", topic, types.Broadcast)
	}
	log.Printf("trying to publish %s to %s", data, subject)
	_, err = n.js.Publish(ctx, subject, data)
	if err != nil {
		return err
	}
	log.Printf("Published message to %s", subject)

	return nil
}
