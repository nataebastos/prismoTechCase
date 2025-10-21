package repo

import (
	"context"
	"prismoTechCase/internal/model"
)

//go:generate mockgen -package repo -destination transaction_mockgen.go . TransactionRepo
type TransactionRepo interface {
	Process(ctx context.Context, t *model.Transaction) error
}
