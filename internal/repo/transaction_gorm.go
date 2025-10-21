package repo

import (
	"context"
	"database/sql"
	"fmt"
	"prismoTechCase/internal/model"

	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

type transactionRepoGorm struct {
	db *gorm.DB
}

func (repo *transactionRepoGorm) Process(ctx context.Context, t *model.Transaction) error {
	return repo.db.Transaction(func(tx *gorm.DB) error {

		if err := tx.Raw(`
	SELECT process_transaction(?, ?, ?) AS transaction_id
`, t.AccountID, t.OperationTypeID, t.Amount).Scan(&t.TransactionID).Error; err != nil {
			return fmt.Errorf("failed to process transaction: %w", err)
		}

		if err := tx.Where("transaction_id = ?", t.TransactionID).First(&t).Error; err != nil {
			return fmt.Errorf("failed to find transaction: %w", err)
		}

		return nil
	}, &sql.TxOptions{Isolation: sql.LevelSerializable})
}

func NewTransactionRepoGorm(i do.Injector) (TransactionRepo, error) {
	return &transactionRepoGorm{
		db: do.MustInvoke[*gorm.DB](i),
	}, nil
}
