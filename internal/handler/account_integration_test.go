//go:build integration

package handler

import (
	"encoding/json"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"prismoTechCase/internal/dto"
	"prismoTechCase/internal/model"
	"testing"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/stretchr/testify/assert"
)

func TestCreateAccountIntegration(t *testing.T) {
	WithIntegrationTestContainer(t, func(i do.Injector) {
		handlers := do.MustInvoke[*AccountHandlers](i)
		db := do.MustInvoke[*gorm.DB](i)

		t.Run("it should create account", func(t *testing.T) {
			requestBody := mustCreateBody(dto.AccountCreateRequestDTO{
				DocumentNumber: "21264465734",
			})

			r := httptest.NewRequest("POST", "/accounts", requestBody)
			rec := httptest.NewRecorder()
			handlers.CreateAccount(rec, r)

			assert.Equal(t, http.StatusOK, rec.Result().StatusCode)

			var responseBody model.Account
			err := json.NewDecoder(rec.Body).Decode(&responseBody)
			if err != nil {
				t.Fatal(err)
			}

			var storedOnDatabase model.Account
			err = db.Where(&model.Account{
				AccountID: responseBody.AccountID,
			}).First(&storedOnDatabase).Error
			if err != nil {
				t.Fatal(err)
			}

			assert.Equal(t, responseBody, storedOnDatabase)
			assert.Equal(t, rec.Code, http.StatusOK)
		})
	})
}
