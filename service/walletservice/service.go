package walletservice

import (
	"fmt"
	"github.com/mreza-mz/walletapp/repository/mysql/mysqltransaction"
	"github.com/mreza-mz/walletapp/repository/mysql/mysqlwallet"
	"math/big"
)

type Service struct {
	walletRepo *mysqlwallet.DB
	txnRepo    *mysqltransaction.DB
}

func New(walletRepo *mysqlwallet.DB, txnRepo *mysqltransaction.DB) Service {
	return Service{walletRepo: walletRepo, txnRepo: txnRepo}
}

func add(a, b string) (string, error) {
	x, ok := new(big.Rat).SetString(a)
	if !ok {
		return "", fmt.Errorf("bad decimal a")
	}
	y, ok := new(big.Rat).SetString(b)
	if !ok {
		return "", fmt.Errorf("bad decimal b")
	}
	return new(big.Rat).Add(x, y).FloatString(8), nil
}
func sub(a, b string) (string, error) {
	x, ok := new(big.Rat).SetString(a)
	if !ok {
		return "", fmt.Errorf("bad decimal a")
	}
	y, ok := new(big.Rat).SetString(b)
	if !ok {
		return "", fmt.Errorf("bad decimal b")
	}
	return new(big.Rat).Sub(x, y).FloatString(8), nil
}
