package dto

import (
	"prismoTechCase/internal/model"
	"time"

	"github.com/shopspring/decimal"
)

type TransactionCreateRequestDTO struct {
	AccountID       uint64              `json:"account_id" validate:"required"`
	OperationTypeID model.OperationType `json:"operation_type_id" validate:"required,oneof=1 2 3 4"`
	Amount          decimal.Decimal     `json:"amount" validate:"required"`
}

type TransactionCreateResponseDTO struct {
	TransactionID   uint64              `json:"transaction_id"`
	AccountID       uint64              `json:"account_id"`
	OperationTypeID model.OperationType `json:"operation_type_id"`
	Amount          decimal.Decimal     `json:"amount"`
	EventDate       time.Time           `json:"event_date"`
}
