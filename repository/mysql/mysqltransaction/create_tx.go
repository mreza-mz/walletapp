package mysqltransaction

import (
	"context"
	"database/sql"
	"github.com/mreza-mz/walletapp/entity"
)

func (d DB) CreateTx(ctx context.Context, tx *sql.Tx, t entity.Transaction) (uint, error) {
	res, err := tx.ExecContext(ctx, `
		INSERT INTO wallet_transactions
		(from_wallet_id, to_wallet_id, amount, type, status, reference_id, reference_type,
		 description, payment_id, verification_code, verified_at, metadata)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.FromWalletID, t.ToWalletID, t.Amount, t.Type, t.Status, t.ReferenceID, t.ReferenceType,
		t.Description, t.PaymentID, t.VerificationCode, t.VerifiedAt, t.MetaJSON,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint(id), nil
}
