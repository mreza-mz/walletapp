package mysqltransaction

import (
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

func scanTransaction(scanner mysql.Scanner) (entity.Transaction, error) {
	var t entity.Transaction
	var fromID, paymentID sql.NullInt64
	var refID sql.NullInt64
	var verifiedAt sql.NullTime
	var verificationCode sql.NullString
	var meta sql.NullString
	err := scanner.Scan(
		&t.ID, &fromID, &t.ToWalletID, &t.Amount, &t.Type, &t.Status,
		&refID, &t.ReferenceType, &t.Description, &paymentID,
		&verificationCode, &verifiedAt, &meta, &t.CreatedAt, &t.UpdatedAt,
	)
	if fromID.Valid {
		v := uint(fromID.Int64)
		t.FromWalletID = &v
	}
	if paymentID.Valid {
		p := uint(paymentID.Int64)
		t.PaymentID = &p
	}
	if refID.Valid {
		r := uint(refID.Int64)
		t.ReferenceID = &r
	}
	if verifiedAt.Valid {
		t.VerifiedAt = &verifiedAt.Time
	}
	if verificationCode.Valid {
		t.VerificationCode = &verificationCode.String
	}
	if meta.Valid {
		t.MetaJSON = &meta.String
	}
	return t, err
}
