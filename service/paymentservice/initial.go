package paymentservice

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/mreza-mz/walletapp/entity"
	"github.com/mreza-mz/walletapp/param"
)

func (s Service) InitPayment(ctx context.Context, req param.InitPaymentReq) (param.InitPaymentRes, error) {
	// 1) create payment
	p := entity.Payment{
		UserID:         req.UserID,
		WalletID:       req.WalletID,
		Amount:         req.Amount,
		Gateway:        req.GatewayType,
		Status:         entity.PaymentPending,
		CallbackURL:    s.config.SuccessCallbackUrl,
		ReferenceID:    req.ReferenceID,
		ReferenceType:  req.ReferenceType,
		IdempotencyKey: req.IdemKey,
		MetadataJSON:   req.MetaJSON,
	}
	pid, err := s.payRepo.Create(ctx, p)
	if err != nil {
		return param.InitPaymentRes{}, err
	}

	// 2) gateway init
	adapter, ok := s.gwRegistry.Get(p.Gateway)
	if !ok {
		return param.InitPaymentRes{}, fmt.Errorf("unsupported gateway: %s", p.Gateway)
	}

	authority, redirectURL, err := adapter.Init(ctx, p)
	if err != nil {
		return param.InitPaymentRes{}, err
	}

	// 3) update authority (Tx inside repo)
	sqlTx, _ := s.payRepo.BeginTx(ctx)
	defer sqlTx.Rollback()
	if err := s.payRepo.UpdateAuthorityTx(ctx, sqlTx, pid, authority); err != nil {
		return param.InitPaymentRes{}, err
	}
	if err := sqlTx.Commit(); err != nil {
		return param.InitPaymentRes{}, err
	}

	// 4) events
	ev := map[string]any{"type": "PaymentInitiated", "payment_id": pid, "user_id": req.UserID, "wallet_id": req.WalletID, "amount": req.Amount, "gateway": p.Gateway.Name()}
	body, _ := json.Marshal(ev)
	_ = s.bus.Publish(ctx, "payments.initiated", body)

	return param.InitPaymentRes{PaymentID: pid, Authority: authority, RedirectURL: redirectURL}, nil
}
