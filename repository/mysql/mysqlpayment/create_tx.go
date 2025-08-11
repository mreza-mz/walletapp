package mysqlpayment

import "context"

import (
	"github.com/mreza-mz/walletapp/entity"
)

func (d *DB) Create(ctx context.Context, p entity.Payment) (uint, error) {
	res, err := d.conn.Conn().ExecContext(ctx, `
		INSERT INTO wallet_payments
		(user_id, wallet_id, amount, gateway, status, authority, is_token_used,
		 credential, callback_url, reference_type, reference_id, idempotency_key,
		 metadata, paid_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.UserID, p.WalletID, p.Amount, p.Gateway, p.Status, p.Authority, p.IsTokenUsed,
		p.Credential, p.CallbackURL, p.ReferenceType, p.ReferenceID, p.IdempotencyKey,
		p.MetadataJSON, p.PaidAt,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint(id), nil
}
