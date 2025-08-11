package mysqlwallet

import (
	"context"
	"database/sql"
	"github.com/mreza-mz/walletapp/adapter/mysql"
	"github.com/mreza-mz/walletapp/entity"
)

type DB struct {
	conn *mysql.DB
}

func New(conn *mysql.DB) *DB {
	return &DB{
		conn: conn,
	}
}

func scanWallet(scanner mysql.Scanner) (entity.Wallet, error) {
	var w entity.Wallet
	err := scanner.Scan(&w.ID, &w.UserID, &w.WalletTypeID, &w.Balance, &w.IsActive, &w.CreatedAt, &w.UpdatedAt)

	return w, err
}

func (d *DB) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return d.conn.Conn().BeginTx(ctx, nil)
}
