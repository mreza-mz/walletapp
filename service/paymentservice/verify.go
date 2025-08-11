package paymentservice

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	wentity "github.com/mreza-mz/walletapp/entity"
	"github.com/mreza-mz/walletapp/param"
)

// VerifyAndDeposit verifies the payment at the correct gateway and, on success,
// marks the payment as paid and credits the user's wallet.
// It supports multiple gateways by resolving the proper verification token:
//   - Zarinpal: uses Authority
//   - Tara / PEP / SEP: use RefID
func (s Service) VerifyAndDeposit(ctx context.Context, req param.VerifyPaymentReq) (param.VerifyPaymentRes, error) {
	// 1) Load payment record (by explicit PaymentID, or by Authority/RefID)
	p, err := s.resolvePayment(ctx, req)
	if err != nil {
		return param.VerifyPaymentRes{}, err
	}
	if p.ID == 0 {
		return param.VerifyPaymentRes{}, fmt.Errorf("payment not found: id=%d", req.PaymentID)
	}

	// 2) Resolve gateway adapter based on payment.Gateway
	adapter, ok := s.gwRegistry.Get(p.Gateway)
	if !ok {
		return param.VerifyPaymentRes{}, fmt.Errorf("unsupported gateway: %s", p.Gateway)
	}

	// 3) Build the correct verification token for the gateway
	token, err := buildVerifyToken(p, req)
	if err != nil {
		return param.VerifyPaymentRes{}, err
	}

	// 4) Verify at gateway (amount must be trusted from DB, NOT user input)
	okV, ref, err := adapter.Verify(ctx, token, p.Amount)
	if err != nil {
		return param.VerifyPaymentRes{}, err
	}

	// 5) Update payment status within a DB transaction
	now := sql.NullTime{Time: time.Now(), Valid: true}
	sqlTx, txErr := s.payRepo.BeginTx(ctx)
	if txErr != nil {
		return param.VerifyPaymentRes{}, txErr
	}
	defer func() { _ = sqlTx.Rollback() }()

	if !okV {
		// Mark payment as failed
		if err := s.payRepo.UpdateStatusTx(ctx, sqlTx, p.ID, wentity.PaymentFailed, nil, true); err != nil {
			return param.VerifyPaymentRes{}, err
		}
		// Optionally store gateway reference (if available)
		if ref != "" {
			_ = s.payRepo.SetGatewayRefTx(ctx, sqlTx, p.ID, ref)
		}
		if err := sqlTx.Commit(); err != nil {
			return param.VerifyPaymentRes{}, err
		}

		// 6) Emit failure events after commit
		body, _ := json.Marshal(map[string]any{
			"type":       "PaymentFailed",
			"payment_id": p.ID,
		})
		_ = s.bus.Publish(ctx, "payments.failed", body)

		return param.VerifyPaymentRes{}, nil
	}

	// Success path
	if err := s.payRepo.UpdateStatusTx(ctx, sqlTx, p.ID, wentity.PaymentPaid, &now, true); err != nil {
		return param.VerifyPaymentRes{}, err
	}
	// Save gateway reference if provided
	if ref != "" {
		_ = s.payRepo.SetGatewayRefTx(ctx, sqlTx, p.ID, ref)
	}

	if err := sqlTx.Commit(); err != nil {
		return param.VerifyPaymentRes{}, err
	}

	// 7) Credit wallet AFTER commit (idempotency is recommended via UNIQUE(payment_id) on transactions)

	_, derr := s.walletSvc.DepositWithLock(ctx, p.WalletID, p.Amount, wentity.Transaction{
		Amount:    p.Amount,
		Type:      wentity.TxTypeDeposit,
		Status:    wentity.TxStatusSuccess,
		PaymentID: &p.ID,
	})
	if derr != nil {
		return param.VerifyPaymentRes{}, derr
	}

	// 8) Emit success events
	body1, _ := json.Marshal(map[string]any{
		"type":       "PaymentSucceeded",
		"payment_id": p.ID,
		"wallet_id":  p.WalletID,
		"amount":     p.Amount,
	})
	_ = s.bus.Publish(ctx, "payments.succeeded", body1)

	body2, _ := json.Marshal(map[string]any{
		"type":       "WalletCredited",
		"wallet_id":  p.WalletID,
		"amount":     p.Amount,
		"payment_id": p.ID,
	})
	_ = s.bus.Publish(ctx, "wallet.credited", body2)

	return param.VerifyPaymentRes{}, nil
}

// resolvePayment loads the payment using the most reliable identifier available,
// preferring PaymentID, then Authority, then RefID.
func (s Service) resolvePayment(ctx context.Context, req param.VerifyPaymentReq) (wentity.Payment, error) {
	// Prefer explicit PaymentID when provided
	if req.PaymentID != 0 {
		return s.payRepo.GetByID(ctx, req.PaymentID)
	}
	// Zarinpal callbacks provide "Authority"
	if req.Authority != "" {
		return s.payRepo.GetByAuthority(ctx, req.Authority)
	}
	// Tara/PEP/SEP callbacks provide "refId" (you need GetByGatewayRef in repository)
	if req.RefID != "" {
		return s.payRepo.GetByRefID(ctx, req.RefID)
	}
	return wentity.Payment{}, fmt.Errorf("no identifier provided (payment_id/authority/ref_id)")
}

// buildVerifyToken returns the correct verification token for the specific gateway.
// - For Zarinpal: returns Authority (req.Authority or payment.Authority)
// - For Tara/PEP/SEP: returns RefID (req.RefID or payment.GatewayRef)
func buildVerifyToken(p wentity.Payment, req param.VerifyPaymentReq) (string, error) {
	switch p.Gateway {
	case wentity.GatewayZarinpal:
		// Zarinpal needs Authority
		if v := firstNonEmpty(req.Authority, deref(p.Authority)); v != "" {
			return v, nil
		}
		return "", fmt.Errorf("missing authority for zarinpal verification")
	case wentity.GatewayTara:
		// Tara/PEP/SEP need RefID
		if v := firstNonEmpty(req.RefID, deref(p.GatewayRef)); v != "" {
			return v, nil
		}
		return "", fmt.Errorf("missing ref_id for %s verification", p.Gateway)
	default:
		// Fallback: try both, authority first then ref
		if v := firstNonEmpty(req.Authority, deref(p.Authority), req.RefID, deref(p.GatewayRef)); v != "" {
			return v, nil
		}
		return "", fmt.Errorf("missing verification token")
	}
}

// utility: returns the first non-empty string
func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// utility: safely deref a *string
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
