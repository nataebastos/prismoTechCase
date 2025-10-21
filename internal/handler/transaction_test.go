package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"prismoTechCase/internal/dto"
	"prismoTechCase/internal/model"
	"prismoTechCase/internal/repo"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func NewMockedTransactionHandlers(t *testing.T) (*TransactionHandlers, *repo.MockTransactionRepo) {
	ctrl := gomock.NewController(t)

	transactionRepo := repo.NewMockTransactionRepo(ctrl)

	h := &TransactionHandlers{
		transactionRepo: transactionRepo,
	}

	return h, transactionRepo
}

func TestProcessTransaction(t *testing.T) {
	successCases := []dto.TransactionCreateRequestDTO{
		{
			AccountID:       1,
			OperationTypeID: 1,
			Amount:          decimal.NewFromFloat(100),
		},
		{
			AccountID:       1,
			OperationTypeID: 2,
			Amount:          decimal.NewFromFloat(100),
		},
		{
			AccountID:       1,
			OperationTypeID: 4,
			Amount:          decimal.NewFromFloat(100),
		},
	}

	for _, c := range successCases {
		t.Run(fmt.Sprintf("it should process %d transaction", c.OperationTypeID), func(t *testing.T) {
			requestBody := mustCreateBody(c)
			r := httptest.NewRequest("POST", "/transactions", requestBody)
			rec := httptest.NewRecorder()

			h, transactionRepo := NewMockedTransactionHandlers(t)

			transactionRepo.EXPECT().Process(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, transaction *model.Transaction) error {
				assert.Equal(t, c.AccountID, transaction.AccountID)
				assert.Equal(t, c.OperationTypeID, transaction.OperationTypeID)
				assert.Equal(t, c.Amount.String(), transaction.Amount.String())
				return nil
			}).Times(1)

			h.ProcessTransaction(rec, r)

			assert.Equal(t, http.StatusOK, rec.Result().StatusCode)
		})
	}
}
