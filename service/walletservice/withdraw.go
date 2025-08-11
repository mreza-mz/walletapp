package walletservice

import (
	"context"
	"fmt"
	"github.com/mreza-mz/walletapp/entity"
	"math/big"
)

func (s Service) WithdrawWithLock(ctx context.Context, walletID uint, amount string, t entity.Transaction) (entity.Transaction, error) {
	sqlTx, err := s.walletRepo.BeginTx(ctx)
	if err != nil {
		return entity.Transaction{}, err
	}
	defer sqlTx.Rollback()

	w, err := s.walletRepo.GetByIDForUpdateTx(ctx, sqlTx, walletID)
	if err != nil {
		return entity.Transaction{}, err
	}

	newBal, err := sub(w.Balance, amount)
	if err != nil {
		return entity.Transaction{}, err
	}
	nb, _ := new(big.Rat).SetString(newBal)
	if nb.Cmp(new(big.Rat)) < 0 {
		return entity.Transaction{}, fmt.Errorf("insufficient funds")
	}

	if err := s.walletRepo.UpdateBalanceTx(ctx, sqlTx, w.ID, newBal); err != nil {
		return entity.Transaction{}, err
	}

	t.FromWalletID = &w.ID
	t.ToWalletID = w.ID
	t.Status = 1
	id, err := s.txnRepo.CreateTx(ctx, sqlTx, t)
	if err != nil {
		return entity.Transaction{}, err
	}
	t.ID = id

	if err := sqlTx.Commit(); err != nil {
		return entity.Transaction{}, err
	}
	return t, nil
}
