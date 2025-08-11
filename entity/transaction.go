package entity

import "time"

type TxType uint8

const (
	_ TxType = iota
	TxTypeDeposit
	TxTypeWithdraw
	TxTypeTransfer
	TxTypeRefund
	TxTypePayment
)

type TxStatus uint8

const (
	_ TxStatus = iota
	TxStatusPending
	TxStatusSuccess
	TxStatusFailed
)

type ReferenceType uint8

const (
	_ ReferenceType = iota
	RefRecharge
	RefInvoice
	RefSubscription
	RefOrder
)

type Transaction struct {
	ID               uint          `json:"id"`
	FromWalletID     *uint         `json:"from_wallet_id,omitempty"`
	ToWalletID       uint          `json:"to_wallet_id"`
	Amount           string        `json:"amount"` // decimal as string
	Type             TxType        `json:"type"`
	Status           TxStatus      `json:"status"`
	ReferenceID      *uint         `json:"reference_id,omitempty"`
	ReferenceType    ReferenceType `json:"reference_type"`
	Description      *string       `json:"description,omitempty"`
	PaymentID        *uint         `json:"payment_id,omitempty"`
	VerificationCode *string       `json:"verification_code,omitempty"`
	VerifiedAt       *time.Time    `json:"verified_at,omitempty"`
	MetaJSON         *string       `json:"meta,omitempty"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}
