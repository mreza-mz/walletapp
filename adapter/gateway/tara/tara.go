package tara

import (
	"context"
	"github.com/mreza-mz/walletapp/entity"
)

func (a *Adapter) ID() entity.GatewayType { return entity.GatewayTara }

func (a *Adapter) Init(ctx context.Context, p entity.Payment) (string, string, error) {
	// return refId/authority, redirect
	return "TARA-AUTH-9", "https://stage-pay.tara360.ir/redirect/...", nil
}

func (a *Adapter) Verify(ctx context.Context, authority string, amount string) (bool, string, error) {
	return true, "TARA-REF-123", nil
}
