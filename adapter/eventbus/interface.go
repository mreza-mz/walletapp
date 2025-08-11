package eventbus

import "context"

type EventBus interface {
	Publish(ctx context.Context, topic string, payload []byte) error
}
