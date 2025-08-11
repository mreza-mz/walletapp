package entity

type EventType string

const (
	EventWalletCredited   EventType = "wallet.credited"
	EventWalletDebited    EventType = "wallet.debited"
	EventPaymentInitiated EventType = "payment.initiated"
	EventPaymentPaid      EventType = "payment.paid"
	EventPaymentFailed    EventType = "payment.failed"
)

type WalletEvent struct {
	Type       EventType
	WalletID   uint
	Amount     string
	TxID       uint
	UserID     uint
	OccurredAt int64
	Meta       map[string]string
}

type PaymentEvent struct {
	Type       EventType
	PaymentID  uint
	UserID     uint
	WalletID   uint
	Amount     string
	Gateway    string
	OccurredAt int64
	Meta       map[string]string
}
