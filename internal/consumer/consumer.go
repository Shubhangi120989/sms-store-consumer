package consumer

import (
	"context"
	"errors"
	"log"

	"sms-store-consumer/internal/config"
	"sms-store-consumer/internal/model"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

type Store interface {
	SaveSMS(ctx context.Context, e model.SMSEvent) error
}

type Consumer struct {
	store Store
}

func NewConsumer(s Store) *Consumer {
	return &Consumer{store: s}
}

func (c *Consumer) Process(ctx context.Context, e model.SMSEvent) error {
	if e.PhoneNumber == "" {
		return errors.New("invalid event: empty phone number")
	}
	return c.store.SaveSMS(ctx, e)
}

func NewKafkaConsumer(cfg config.Config) (*kafka.Consumer, error) {
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers":  cfg.BootstrapServers,
		"security.protocol":  "SASL_SSL",
		"sasl.mechanisms":    "PLAIN",
		"sasl.username":      cfg.Username,
		"sasl.password":      cfg.Password,
		"group.id":           cfg.GroupID,
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": false,
	})

	if err != nil {
		return nil, err
	}

	log.Println("Kafka consumer created")
	return c, nil
}
