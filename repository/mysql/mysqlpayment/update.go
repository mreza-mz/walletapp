package mysqlpayment

import (
	"context"
	"database/sql"
	"github.com/mreza-mz/walletapp/entity"
)

func (d *DB) UpdateAuthorityTx(ctx context.Context, tx *sql.Tx, paymentID uint, authority string) error {
	_, err := tx.ExecContext(ctx, `UPDATE wallet_payments SET authority = ? WHERE id = ?`, authority, paymentID)
	return err
}

func (d *DB) UpdateStatusTx(ctx context.Context, tx *sql.Tx, paymentID uint, status entity.PaymentStatus, paidAt *sql.NullTime, isTokenUsed bool) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE wallet_payments
		SET status = ?, is_token_used = ?, paid_at = COALESCE(?, paid_at)
		WHERE id = ?`, status, isTokenUsed, paidAt, paymentID)
	return err
}

func (d *DB) SetGatewayRefTx(ctx context.Context, tx *sql.Tx, paymentID uint, ref string) error {
	const q = `UPDATE wallet_payments SET gateway_ref = ?, updated_at = NOW() WHERE id = ?`
	_, err := tx.ExecContext(ctx, q, ref, paymentID)
	return err
}

func (d *DB) SetGatewayRef(ctx context.Context, paymentID uint, ref string) error {
	const q = `UPDATE wallet_payments SET gateway_ref = ?, updated_at = NOW() WHERE id = ?`
	_, err := d.conn.Conn().ExecContext(ctx, q, ref, paymentID)
	return err
}
