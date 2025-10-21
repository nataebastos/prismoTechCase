package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"prismoTechCase/internal/dto"
	"prismoTechCase/internal/model"
	"prismoTechCase/internal/repo"
	"testing"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func mustCreateBody(a any) *bytes.Buffer {
	data, err := json.Marshal(a)
	if err != nil {
		panic(err)
	}

	return bytes.NewBuffer(data)
}

func NewMockedAccountHandlers(t *testing.T) (*AccountHandlers, *repo.MockAccountRepo) {
	ctrl := gomock.NewController(t)

	accountRepo := repo.NewMockAccountRepo(ctrl)

	h := &AccountHandlers{
		accountRepo: accountRepo,
	}

	return h, accountRepo
}

func TestCreateAccount(t *testing.T) {
	invalidDocumentNumberCases := []dto.AccountCreateRequestDTO{
		{DocumentNumber: "12312312312"},
		{DocumentNumber: "11111111111"},
		{DocumentNumber: "212.644.657.34"},
		{DocumentNumber: "12312312312"},
		{DocumentNumber: "invalid"},
	}

	for _, c := range invalidDocumentNumberCases {
		t.Run(fmt.Sprintf("it should return 400 if document number is invalid: %s", c.DocumentNumber), func(t *testing.T) {
			requestBody := mustCreateBody(c)
			r := httptest.NewRequest("POST", "/accounts", requestBody)
			rec := httptest.NewRecorder()

			h, _ := NewMockedAccountHandlers(t)

			h.CreateAccount(rec, r)

			assert.Equal(t, rec.Result().StatusCode, http.StatusBadRequest)
		})
	}

	t.Run("it should create account", func(t *testing.T) {
		requestBody := mustCreateBody(dto.AccountCreateRequestDTO{
			DocumentNumber: "21264465734",
		})
		r := httptest.NewRequest("POST", "/accounts", requestBody)
		rec := httptest.NewRecorder()

		h, accountRepo := NewMockedAccountHandlers(t)

		accountRepo.EXPECT().Create(gomock.Any(), &model.Account{
			AccountID:      0,
			DocumentNumber: "21264465734",
		}).Return(nil).Times(1)

		h.CreateAccount(rec, r)

		assert.Equal(t, http.StatusOK, rec.Result().StatusCode)
	})

}

func TestGetAccount(t *testing.T) {
	t.Run("it should return 400 if account id is invalid", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/accounts/asd", nil)
		r.SetPathValue("accountId", "asd")
		rec := httptest.NewRecorder()

		h, _ := NewMockedAccountHandlers(t)

		h.GetAccount(rec, r)

		json.NewDecoder(rec.Body).Decode(&HttpError{})

		assert.Equal(t, rec.Result().StatusCode, http.StatusBadRequest)
	})

	t.Run("it should get account", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/accounts/1", nil)
		r.SetPathValue("accountId", "1")
		rec := httptest.NewRecorder()

		h, accountRepo := NewMockedAccountHandlers(t)

		accountRepo.EXPECT().FindByID(gomock.Any(), uint64(1)).Return(&model.Account{
			AccountID:      1,
			DocumentNumber: "21264465734",
		}, nil).Times(1)

		h.GetAccount(rec, r)

		var responseBody dto.AccountGetResponseDTO
		json.NewDecoder(rec.Body).Decode(&responseBody)

		assert.Equal(t, http.StatusOK, rec.Result().StatusCode)
		assert.Equal(t, responseBody.AccountID, uint64(1))
		assert.Equal(t, responseBody.DocumentNumber, "21264465734")
	})
}
