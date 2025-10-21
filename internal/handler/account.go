package handler

import (
	"encoding/json"
	"net/http"
	"prismoTechCase/internal/dto"
	"prismoTechCase/internal/model"
	"prismoTechCase/internal/repo"
	"strconv"

	"github.com/samber/do/v2"
)

type AccountHandlers struct {
	accountRepo repo.AccountRepo
}

func NewAccountHandlers(i do.Injector) (*AccountHandlers, error) {
	accountRepo, err := do.Invoke[repo.AccountRepo](i)
	if err != nil {
		return nil, err
	}

	return &AccountHandlers{
		accountRepo: accountRepo,
	}, nil
}
func (h *AccountHandlers) Register(r *http.ServeMux) {
	r.HandleFunc("POST /accounts", h.CreateAccount)
	r.HandleFunc("GET /accounts/{accountId}", h.GetAccount)
}

// CreateAccount godoc
//
//	@Summary		Create an account
//	@Description	Create an account
//	@Tags			accounts
//	@Accept			json
//	@Produce		json
//	@Param			account	body		dto.AccountCreateRequestDTO	true	"Account"
//	@Success		200		{object}	dto.AccountCreateResponseDTO
//	@Failure		400		{object}	HttpError
//	@Failure		500		{object}	HttpError
//	@Router			/accounts [post]
func (h *AccountHandlers) CreateAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.AccountCreateRequestDTO
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		HandleError(w, err)
		return
	}

	err = dto.Validate.Struct(req)
	if err != nil {
		HandleError(w, err)
		return
	}

	account := &model.Account{
		DocumentNumber: req.DocumentNumber,
	}

	err = h.accountRepo.Create(ctx, account)
	if err != nil {
		HandleError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(&dto.AccountCreateResponseDTO{
		AccountID:      account.AccountID,
		DocumentNumber: account.DocumentNumber,
	})
	if err != nil {
		HandleError(w, err)
		return
	}
}

// GetAccount godoc
//
//	@Summary		Get an account
//	@Description	Get an account
//	@Tags			accounts
//	@Accept			json
//	@Produce		json
//	@Param			accountId	path		uint64	true	"Account ID"
//	@Success		200			{object}	dto.AccountGetResponseDTO
//	@Failure		400			{object}	HttpError
//	@Failure		500			{object}	HttpError
//	@Router			/accounts/{accountId} [get]
func (h *AccountHandlers) GetAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accountId, err := strconv.ParseUint(r.PathValue("accountId"), 10, 64)
	if err != nil {
		HandleError(w, &HttpError{
			statusCode:   http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	account, err := h.accountRepo.FindByID(ctx, accountId)
	if err != nil {
		HandleError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(&dto.AccountGetResponseDTO{
		AccountID:      account.AccountID,
		DocumentNumber: account.DocumentNumber,
	})
	if err != nil {
		HandleError(w, err)
		return
	}
}
