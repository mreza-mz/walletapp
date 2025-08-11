package eventbus

import (
	"context"
	"github.com/rabbitmq/amqp091-go"
)

type Bus struct {
	ch *amqp091.Channel
}

type Config struct {
	URL string `koanf:"url"`
}

func New(conn *amqp091.Connection) (*Bus, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	return &Bus{ch: ch}, nil
}

func (b *Bus) Publish(ctx context.Context, topic string, payload []byte) error {
	return b.ch.PublishWithContext(ctx,
		"",    // default exchange (direct to queue) or exchange
		topic, // routing key = queue name or routing key
		false, false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        payload,
		},
	)
}
