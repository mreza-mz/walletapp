package walletservice

import (
	"context"
	"github.com/mreza-mz/walletapp/entity"
)

func (s Service) DepositWithLock(ctx context.Context, walletID uint, amount string, t entity.Transaction) (entity.Transaction, error) {
	sqlTx, err := s.walletRepo.BeginTx(ctx)
	if err != nil {
		return entity.Transaction{}, err
	}
	defer sqlTx.Rollback()

	w, err := s.walletRepo.GetByIDForUpdateTx(ctx, sqlTx, walletID)
	if err != nil {
		return entity.Transaction{}, err
	}

	newBal, err := add(w.Balance, amount)
	if err != nil {
		return entity.Transaction{}, err
	}

	if err := s.walletRepo.UpdateBalanceTx(ctx, sqlTx, w.ID, newBal); err != nil {
		return entity.Transaction{}, err
	}

	t.ToWalletID = w.ID
	t.Status = entity.TxStatusSuccess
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
