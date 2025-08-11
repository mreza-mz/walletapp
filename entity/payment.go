package entity

import "time"

type PaymentStatus uint8

const (
	_ PaymentStatus = iota
	PaymentPending
	PaymentPaid
	PaymentFailed
)

type Payment struct {
	ID             uint
	UserID         uint
	WalletID       uint
	Amount         string
	Gateway        GatewayType
	Status         PaymentStatus
	Authority      *string
	GatewayRef     *string
	IsTokenUsed    bool
	Credential     *string
	CallbackURL    string
	ReferenceID    uint
	ReferenceType  ReferenceType
	IdempotencyKey *string
	MetadataJSON   *string
	PaidAt         *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
