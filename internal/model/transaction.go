package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type OperationType uint32

const (
	NormalOperationType OperationType = iota + 1
	InstallmentsOperationType
	WithdrawalOperationType
	CreditVoucherOperationType
)

type Transaction struct {
	TransactionID   uint64          `json:"transaction_id" gorm:"primaryKey"`
	AccountID       uint64          `json:"account_id"`
	Account         *Account        `json:"-" gorm:"foreignKey:AccountID;references:AccountID"`
	OperationTypeID OperationType   `json:"operation_type_id"`
	Amount          decimal.Decimal `json:"amount"`
	EventDate       time.Time       `json:"event_date"`
	Balance         decimal.Decimal `json:"balance"`
}
