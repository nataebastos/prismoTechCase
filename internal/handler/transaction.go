package handler

import (
	"encoding/json"
	"net/http"
	"prismoTechCase/internal/dto"
	"prismoTechCase/internal/model"
	"prismoTechCase/internal/repo"

	"github.com/samber/do/v2"
)

type TransactionHandlers struct {
	transactionRepo repo.TransactionRepo
}

func NewTransactionHandlers(i do.Injector) (*TransactionHandlers, error) {
	transactionRepo, err := do.Invoke[repo.TransactionRepo](i)
	if err != nil {
		return nil, err
	}

	return &TransactionHandlers{
		transactionRepo: transactionRepo,
	}, nil
}

func (h *TransactionHandlers) Register(r *http.ServeMux) {
	r.HandleFunc("POST /transactions", h.ProcessTransaction)
}

// ProcessTransaction godoc
// @Summary      Process a transaction
// @Description  Process a transaction
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        transaction  body      dto.TransactionCreateRequestDTO  true  "Transaction"
// @Success      200  {object}  dto.TransactionCreateResponseDTO
// @Failure      400  {object}  HttpError
// @Failure      500  {object}  HttpError
// @Router       /transactions [post]
func (h *TransactionHandlers) ProcessTransaction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.TransactionCreateRequestDTO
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

	transaction := &model.Transaction{
		AccountID:       req.AccountID,
		OperationTypeID: req.OperationTypeID,
		Amount:          req.Amount,
	}

	err = h.transactionRepo.Process(ctx, transaction)
	if err != nil {
		HandleError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(&dto.TransactionCreateResponseDTO{
		TransactionID:   transaction.TransactionID,
		AccountID:       transaction.AccountID,
		OperationTypeID: transaction.OperationTypeID,
		Amount:          transaction.Amount,
		EventDate:       transaction.EventDate,
	})
	if err != nil {
		HandleError(w, err)
		return
	}
}
