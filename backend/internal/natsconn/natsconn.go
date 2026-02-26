package natsconn

import (
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	StreamName         = "REVOCATION"
	SubjectRemoveGroup = "revocation.remove_group"
	ConsumerName       = "revocation-worker"
	MaxDeliverAttempts = 3
)

func Connect(natsURL string) (*nats.Conn, error) {
	nc, err := nats.Connect(natsURL,
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2*time.Second),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(_ *nats.Conn) {
			log.Println("NATS reconnected")
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	log.Printf("Connected to NATS at %s", natsURL)
	return nc, nil
}

func RevocationStreamConfig() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:      StreamName,
		Subjects:  []string{"revocation.>"},
		Retention: jetstream.WorkQueuePolicy,
		MaxAge:    24 * time.Hour,
		Storage:   jetstream.FileStorage,
	}
}

func RevocationConsumerConfig() jetstream.ConsumerConfig {
	return jetstream.ConsumerConfig{
		Name:          ConsumerName,
		Durable:       ConsumerName,
		AckWait:       30 * time.Second,
		MaxDeliver:    MaxDeliverAttempts,
		BackOff:       []time.Duration{1 * time.Minute, 5 * time.Minute, 25 * time.Minute},
		FilterSubject: SubjectRemoveGroup,
	}
}
