package entity

import "time"

type Wallet struct {
	ID           uint       `json:"id"`
	UserID       uint       `json:"user_id"`
	WalletTypeID uint       `json:"wallet_type_id"`
	Balance      string     `json:"balance"` // decimal as string
	IsActive     bool       `json:"is_active"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty"`
}
