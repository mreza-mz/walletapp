package mysqlwallet

import (
	"context"
	"database/sql"
	"github.com/mreza-mz/walletapp/entity"
)

func (d *DB) GetByIDForUpdateTx(ctx context.Context, tx *sql.Tx, walletID uint) (entity.Wallet, error) {
	row := tx.QueryRowContext(ctx, `
		SELECT id,user_id,wallet_type_id,balance,is_active,created_at,updated_at
		FROM wallet_wallets WHERE id = ? FOR UPDATE`, walletID)
	return scanWallet(row)
}

func (d *DB) UpdateBalanceTx(ctx context.Context, tx *sql.Tx, walletID uint, newBalance string) error {
	_, err := tx.ExecContext(ctx, `UPDATE wallet_wallets SET balance = ? WHERE id = ?`, newBalance, walletID)
	return err
}
