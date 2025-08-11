package gateway

import (
	"context"
	"github.com/mreza-mz/walletapp/entity"
)

type Gateway interface {
	Init(ctx context.Context, p entity.Payment) (authority string, redirectURL string, err error)
	Verify(ctx context.Context, authority string, amount string) (ok bool, ref string, err error)
	ID() entity.GatewayType
}

type Registry struct {
	adapters map[entity.GatewayType]Gateway
}

func NewRegistry(adapters ...Gateway) *Registry {
	m := make(map[entity.GatewayType]Gateway, len(adapters))
	for _, a := range adapters {
		m[a.ID()] = a
	}
	return &Registry{adapters: m}
}

func (r *Registry) Get(gt entity.GatewayType) (Gateway, bool) {
	g, ok := r.adapters[gt]
	return g, ok
}
