package repo

import (
	"context"
	"prismoTechCase/internal/model"

	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

type accountRepoGorm struct {
	db *gorm.DB
}

func (repo *accountRepoGorm) Create(ctx context.Context, a *model.Account) error {
	return repo.db.Create(a).Error
}

func (repo *accountRepoGorm) FindByID(ctx context.Context, accountId uint64) (*model.Account, error) {
	var a model.Account
	err := repo.db.First(&a, accountId).Error
	if err != nil {
		return nil, err
	}

	return &a, nil
}

func NewAccountRepoGorm(i do.Injector) (AccountRepo, error) {
	return &accountRepoGorm{
		db: do.MustInvoke[*gorm.DB](i),
	}, nil
}
