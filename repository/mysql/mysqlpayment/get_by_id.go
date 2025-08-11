package mysqlpayment

import (
	"context"
	"database/sql"
	"github.com/mreza-mz/walletapp/entity"
)

func (d *DB) GetByAuthority(ctx context.Context, authority string) (entity.Payment, error) {
	row := d.conn.Conn().QueryRowContext(ctx, `
	 SELECT id, user_id, wallet_id, amount, gateway, status, authority, is_token_used, credential, callback_url,
	        reference_type, reference_id, idempotency_key, metadata, paid_at, created_at, updated_at
	 FROM wallet_payments WHERE authority = ?`, authority)
	return scanPayment(row)
}

func (d *DB) GetByRefID(ctx context.Context, refID string) (entity.Payment, error) {
	row := d.conn.Conn().QueryRowContext(ctx, `
	 SELECT id, user_id, wallet_id, amount, gateway, status, authority, is_token_used, credential, callback_url,
	        reference_type, reference_id, idempotency_key, metadata, paid_at, created_at, updated_at
	 FROM wallet_payments WHERE gateway_ref = ?`, refID)
	return scanPayment(row)
}

func (d *DB) GetByID(ctx context.Context, id uint) (entity.Payment, error) {
	row := d.conn.Conn().QueryRowContext(ctx, `
	 SELECT id, user_id, wallet_id, amount, gateway, status, authority, is_token_used, credential, callback_url,
	        reference_type, reference_id, idempotency_key, metadata, paid_at, created_at, updated_at
	 FROM wallet_payments WHERE id = ?`, id)
	return scanPayment(row)
}

func (d *DB) GetByIDTx(ctx context.Context, tx *sql.Tx, id uint) (entity.Payment, error) {
	row := tx.QueryRowContext(ctx, `
	 SELECT id, user_id, wallet_id, amount, gateway, status, authority, is_token_used, credential, callback_url,
	        reference_type, reference_id, idempotency_key, metadata, paid_at, created_at, updated_at
	 FROM wallet_payments WHERE id = ? FOR UPDATE`, id)
	return scanPayment(row)
}
