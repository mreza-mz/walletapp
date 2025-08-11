package mysqlpayment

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

func scanPayment(scanner mysql.Scanner) (entity.Payment, error) {
	var p entity.Payment
	var authority, credential, callback, meta sql.NullString
	var paidAt sql.NullTime
	err := scanner.Scan(
		&p.ID, &p.UserID, &p.WalletID, &p.Amount, &p.Gateway, &p.Status,
		&authority, &p.IsTokenUsed, &credential, &callback,
		&p.ReferenceType, &p.ReferenceID, &p.IdempotencyKey, &meta, &paidAt,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if authority.Valid {
		p.Authority = &authority.String
	}
	if credential.Valid {
		p.Credential = &credential.String
	}
	if callback.Valid {
		p.CallbackURL = callback.String
	}
	if meta.Valid {
		p.MetadataJSON = &meta.String
	}
	if paidAt.Valid {
		p.PaidAt = &paidAt.Time
	}
	return p, err
}

func (d *DB) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return d.conn.Conn().BeginTx(ctx, nil)
}
