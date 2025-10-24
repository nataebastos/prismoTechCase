//go:build integration

package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"prismoTechCase/internal/dto"
	"prismoTechCase/internal/model"
	"testing"

	"github.com/samber/do/v2"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestProcessTransactionIntegration(t *testing.T) {
	WithIntegrationTestContainer(t, func(i do.Injector) {
		handlers := do.MustInvoke[*TransactionHandlers](i)
		db := do.MustInvoke[*gorm.DB](i)

		account := &model.Account{
			DocumentNumber: "21264465734",
		}

		err := db.Create(account).Error
		if err != nil {
			t.Fatal(err)
		}

		t.Run("it should process normal purchase transaction", func(t *testing.T) {
			requestBody := mustCreateBody(dto.TransactionCreateRequestDTO{
				AccountID:       account.AccountID,
				OperationTypeID: 1,
				Amount:          decimal.NewFromFloat(100),
			})

			r := httptest.NewRequest("POST", "/transactions", requestBody)
			rec := httptest.NewRecorder()
			handlers.ProcessTransaction(rec, r)

			assert.Equal(t, http.StatusOK, rec.Result().StatusCode)

			var responseBody dto.TransactionCreateResponseDTO
			err = json.NewDecoder(rec.Body).Decode(&responseBody)
			if err != nil {
				t.Fatal(err)
			}

			var storedOnDatabase model.Transaction
			err = db.Where(&model.Transaction{
				TransactionID: responseBody.TransactionID,
			}).First(&storedOnDatabase).Error
			if err != nil {
				t.Fatal(err)
			}

			assert.True(t, responseBody.Amount.IsNegative(), "Amount for normal purchase should be negative")

			assert.Equal(t, rec.Code, http.StatusOK)
			assert.Equal(t, responseBody.TransactionID, storedOnDatabase.TransactionID)
			assert.Equal(t, responseBody.AccountID, storedOnDatabase.AccountID)
			assert.Equal(t, responseBody.OperationTypeID, storedOnDatabase.OperationTypeID)
			assert.Equal(t, responseBody.Amount.String(), storedOnDatabase.Amount.String())
		})

		t.Run("it should process withdrawal transaction", func(t *testing.T) {
			requestBody := mustCreateBody(dto.TransactionCreateRequestDTO{
				AccountID:       account.AccountID,
				OperationTypeID: 2,
				Amount:          decimal.NewFromFloat(100),
			})

			r := httptest.NewRequest("POST", "/transactions", requestBody)
			rec := httptest.NewRecorder()
			handlers.ProcessTransaction(rec, r)

			assert.Equal(t, http.StatusOK, rec.Result().StatusCode)

			var responseBody dto.TransactionCreateResponseDTO
			err = json.NewDecoder(rec.Body).Decode(&responseBody)
			if err != nil {
				t.Fatal(err)
			}

			var storedOnDatabase model.Transaction
			err = db.Where(&model.Transaction{
				TransactionID: responseBody.TransactionID,
			}).First(&storedOnDatabase).Error
			if err != nil {
				t.Fatal(err)
			}

			assert.True(t, responseBody.Amount.IsNegative(), "Amount for withdrawal should be negative")

			assert.Equal(t, rec.Code, http.StatusOK)
			assert.Equal(t, responseBody.TransactionID, storedOnDatabase.TransactionID)
			assert.Equal(t, responseBody.AccountID, storedOnDatabase.AccountID)
			assert.Equal(t, responseBody.OperationTypeID, storedOnDatabase.OperationTypeID)
			assert.Equal(t, responseBody.Amount.String(), storedOnDatabase.Amount.String())
		})

		t.Run("it should process credit voucher transaction", func(t *testing.T) {
			requestBody := mustCreateBody(dto.TransactionCreateRequestDTO{
				AccountID:       account.AccountID,
				OperationTypeID: 4,
				Amount:          decimal.NewFromFloat(100),
			})

			r := httptest.NewRequest("POST", "/transactions", requestBody)
			rec := httptest.NewRecorder()
			handlers.ProcessTransaction(rec, r)

			assert.Equal(t, http.StatusOK, rec.Result().StatusCode)

			var responseBody dto.TransactionCreateResponseDTO
			err = json.NewDecoder(rec.Body).Decode(&responseBody)
			if err != nil {
				t.Fatal(err)
			}

			var storedOnDatabase model.Transaction
			err = db.Where(&model.Transaction{
				TransactionID: responseBody.TransactionID,
			}).First(&storedOnDatabase).Error
			if err != nil {
				t.Fatal(err)
			}

			assert.True(t, responseBody.Amount.IsPositive(), "Amount for credit voucher should be positive")

			assert.Equal(t, rec.Code, http.StatusOK)
			assert.Equal(t, responseBody.TransactionID, storedOnDatabase.TransactionID)
			assert.Equal(t, responseBody.AccountID, storedOnDatabase.AccountID)
			assert.Equal(t, responseBody.OperationTypeID, storedOnDatabase.OperationTypeID)
			assert.Equal(t, responseBody.Amount.String(), storedOnDatabase.Amount.String())
		})

		t.Run("it should debit then credit", func(t *testing.T) {
			account := &model.Account{
				DocumentNumber: "65604336505",
			}

			err := db.Create(account).Error
			if err != nil {
				t.Fatal(err)
			}

			{
				requestBody := mustCreateBody(dto.TransactionCreateRequestDTO{
					AccountID:       account.AccountID,
					OperationTypeID: 1,
					Amount:          decimal.NewFromFloat(100),
				})

				r := httptest.NewRequest("POST", "/transactions", requestBody)
				rec := httptest.NewRecorder()
				handlers.ProcessTransaction(rec, r)
				assert.Equal(t, http.StatusOK, rec.Result().StatusCode)
			}

			{
				requestBody := mustCreateBody(dto.TransactionCreateRequestDTO{
					AccountID:       account.AccountID,
					OperationTypeID: 1,
					Amount:          decimal.NewFromFloat(100),
				})

				r := httptest.NewRequest("POST", "/transactions", requestBody)
				rec := httptest.NewRecorder()
				handlers.ProcessTransaction(rec, r)
				assert.Equal(t, http.StatusOK, rec.Result().StatusCode)
			}

			{
				requestBody := mustCreateBody(dto.TransactionCreateRequestDTO{
					AccountID:       account.AccountID,
					OperationTypeID: 4,
					Amount:          decimal.NewFromFloat(250),
				})

				r := httptest.NewRequest("POST", "/transactions", requestBody)
				rec := httptest.NewRecorder()
				handlers.ProcessTransaction(rec, r)
				assert.Equal(t, http.StatusOK, rec.Result().StatusCode)
				var responseBody dto.TransactionCreateResponseDTO
				err = json.NewDecoder(rec.Body).Decode(&responseBody)
				if err != nil {
					t.Fatal(err)
				}

				var storedOnDatabase model.Transaction
				err = db.Where(&model.Transaction{
					TransactionID: responseBody.TransactionID,
				}).First(&storedOnDatabase).Error
				if err != nil {
					t.Fatal(err)
				}

				assert.Equal(t, responseBody.TransactionID, storedOnDatabase.TransactionID)
				assert.Equal(t, "50", storedOnDatabase.Balance.String())
			}
		})
	})
}
