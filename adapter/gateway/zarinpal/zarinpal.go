package zarinpal

import (
	"context"
	"fmt"
	"github.com/mreza-mz/walletapp/entity"
	"github.com/mreza-mz/walletapp/pkg/httpapi"
	"github.com/mreza-mz/walletapp/pkg/money"
)

type requestResp struct {
	Data struct {
		Code      int    `json:"code"`
		Message   string `json:"message"`
		Authority string `json:"authority"`
		FeeType   string `json:"fee_type"`
		Fee       int    `json:"fee"`
	} `json:"data"`
	Errors any `json:"errors"`
}

type verifyResp struct {
	Data struct {
		Code     int    `json:"code"`
		Message  string `json:"message"`
		CardHash string `json:"card_hash"`
		CardPan  string `json:"card_pan"`
		RefID    any    `json:"ref_id"`
		FeeType  string `json:"fee_type"`
		Fee      int    `json:"fee"`
	} `json:"data"`
	Errors any `json:"errors"`
}

func (a *Adapter) ID() entity.GatewayType { return entity.GatewayZarinpal }
func (a *Adapter) Init(ctx context.Context, p entity.Payment) (authority string, redirectURL string, err error) {
	amt, err := money.ToMinorUnits(p.Amount, money.AmountPolicy{Scale: 0})
	if err != nil {
		return "", "", fmt.Errorf("invalid amount: %w", err)
	}
	payload := map[string]any{
		"merchant_id":  a.cfg.MerchantID,
		"amount":       amt,
		"callback_url": p.CallbackURL,
		"description":  firstNonEmpty(string(p.ReferenceType), a.cfg.DefaultDescription, "Payment"),
	}
	if a.cfg.Currency != "" {
		payload["currency"] = a.cfg.Currency // "IRR" or "IRT"
	}
	if len(a.cfg.DefaultMetadata) > 0 {
		payload["metadata"] = a.cfg.DefaultMetadata
	}

	headers := []httpapi.Header{
		{Key: "Content-Type", Value: "application/json"},
		{Key: "Accept", Value: "application/json"},
	}

	res, err := httpapi.PostGeneric[requestResp, map[string]any](
		ctx,
		a.apiBase()+"/request.json",
		payload,
		headers...,
	)
	if err != nil {
		return "", "", err
	}
	if res.Failed() {
		return "", "", fmt.Errorf("zarinpal request failed: code=%d, err=%v", res.Code, res.ErrorData)
	}
	if res.Data.Data.Code != 100 {
		return "", "", fmt.Errorf("zarinpal unexpected code: %d (%s)", res.Data.Data.Code, res.Data.Data.Message)
	}

	authority = res.Data.Data.Authority
	redirectURL = a.startPayBase() + authority
	return authority, redirectURL, nil
}

// ———————————————— Verify ————————————————

func (a *Adapter) Verify(ctx context.Context, authority string, amount string) (ok bool, ref string, err error) {
	amt, err := money.ToMinorUnits(amount, money.AmountPolicy{Scale: 0})
	if err != nil {
		return false, "", fmt.Errorf("invalid amount: %w", err)
	}

	payload := map[string]any{
		"merchant_id": a.cfg.MerchantID,
		"amount":      amt,
		"authority":   authority,
	}

	headers := []httpapi.Header{
		{Key: "Content-Type", Value: "application/json"},
		{Key: "Accept", Value: "application/json"},
	}

	res, err := httpapi.PostGeneric[verifyResp, map[string]any](
		ctx,
		a.apiBase()+"/verify.json",
		payload,
		headers...,
	)
	if err != nil {
		return false, "", err
	}
	if res.Failed() {
		return false, "", fmt.Errorf("zarinpal verify failed: code=%d, err=%v", res.Code, res.ErrorData)
	}

	code := res.Data.Data.Code
	switch code {
	case 100, 101: // 100=موفق (اولین وریفای)، 101=موفق ولی قبلاً وریفای شده
		return true, fmt.Sprintf("%v", res.Data.Data.RefID), nil
	default:
		return false, "", fmt.Errorf("zarinpal verify not ok: code=%d (%s)", code, res.Data.Data.Message)
	}
}

// ———————————————— Helpers ————————————————
func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}
