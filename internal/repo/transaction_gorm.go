package repo

import (
	"context"
	"database/sql"
	"fmt"
	"prismoTechCase/internal/model"
	"time"

	"github.com/samber/do/v2"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type transactionRepoGorm struct {
	db *gorm.DB
}

func (repo *transactionRepoGorm) Process(ctx context.Context, t *model.Transaction) error {
	return repo.db.Transaction(func(tx *gorm.DB) error {
		if t.OperationTypeID == model.CreditVoucherOperationType {
			t.Amount = t.Amount.Abs()

			amountToCredit := t.Amount

			t.Balance = t.Amount

			var transactionsToDebit []*model.Transaction
			err := tx.Where("balance < 0 AND account_id = ?", t.AccountID).Order("transaction_id ASC").Find(&transactionsToDebit).Error
			if err != nil {
				return fmt.Errorf("failed to find transactions to credit: %w", err)
			}

			for i := range transactionsToDebit {
				if amountToCredit.GreaterThan(decimal.NewFromInt(0)) {
					newBalance := transactionsToDebit[i].Balance

					if newBalance.Add(amountToCredit).GreaterThan(decimal.NewFromInt(0)) {
						newBalance = decimal.NewFromInt(0)
						amountToCredit = amountToCredit.Add(transactionsToDebit[i].Balance)
					} else {
						newBalance = newBalance.Add(amountToCredit)
						amountToCredit = decimal.NewFromInt(0)
					}

					result := tx.Model(&model.Transaction{}).Where("transaction_id = ? AND balance = ? AND account_id = ?", transactionsToDebit[i].TransactionID, transactionsToDebit[i].Balance, t.AccountID).Update("balance", newBalance)
					if result.RowsAffected == 0 {
						return fmt.Errorf("balance changed")
					}

					if result.Error != nil {
						return fmt.Errorf("failed to update transaction balance: %w", err)
					}
				} else {
					break
				}
			}

			t.Balance = amountToCredit
			t.EventDate = time.Now()

			return tx.Save(t).Error
		} else {
			t.Amount = t.Amount.Abs().Neg()
			t.Balance = t.Amount
			t.EventDate = time.Now()

			return tx.Save(t).Error
		}
	}, &sql.TxOptions{Isolation: sql.LevelSerializable})
}

func NewTransactionRepoGorm(i do.Injector) (TransactionRepo, error) {
	return &transactionRepoGorm{
		db: do.MustInvoke[*gorm.DB](i),
	}, nil
}
