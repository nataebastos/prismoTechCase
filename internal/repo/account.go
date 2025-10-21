package repo

import (
	"context"
	"prismoTechCase/internal/model"
)

//go:generate mockgen -package repo -destination account_mockgen.go . AccountRepo
type AccountRepo interface {
	FindByID(ctx context.Context, accountId uint64) (*model.Account, error)
	Create(ctx context.Context, a *model.Account) error
}
