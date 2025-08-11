package param

import "github.com/mreza-mz/walletapp/entity"

type InitPaymentReq struct {
	UserID        uint
	WalletID      uint                 `json:"wallet_id" validate:"required"`
	Amount        string               `json:"amount" validate:"required"` // decimal string
	CallbackURL   *string              `json:"callback_url"`
	ReferenceID   uint                 `json:"reference_id"`
	ReferenceType entity.ReferenceType `json:"reference_type"`
	GatewayType   entity.GatewayType   `json:"gateway_type"`
	IdemKey       *string              `json:"idempotency_key"`
	MetaJSON      *string              `json:"metadata"`
}

type InitPaymentRes struct {
	PaymentID   uint   `json:"payment_id"`
	Authority   string `json:"authority"`
	RedirectURL string `json:"redirect_url"`
}

type VerifyPaymentReq struct {
	PaymentID uint   `json:"payment_id" validate:"required"`
	Authority string `json:"authority" `
	RefID     string `json:"RefID" `
}

type VerifyPaymentRes struct {
	Status     string `json:"status"` // "paid" | "failed"
	PaymentID  uint   `json:"payment_id"`
	OK         bool
	GatewayRef string
}

type DepositReq struct {
	WalletID uint   `json:"wallet_id" validate:"required"`
	Amount   string `json:"amount" validate:"required"`
}

type WithdrawReq struct {
	WalletID uint   `json:"wallet_id" validate:"required"`
	Amount   string `json:"amount" validate:"required"`
}

type TransferReq struct {
	FromWalletID uint   `json:"from_wallet_id" validate:"required"`
	ToWalletID   uint   `json:"to_wallet_id" validate:"required,nefield=FromWalletID"`
	Amount       string `json:"amount" validate:"required"`
}

type TxRes struct {
	TransactionID uint   `json:"transaction_id"`
	Status        string `json:"status"`
}
