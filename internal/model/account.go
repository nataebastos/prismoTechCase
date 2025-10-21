package model

type Account struct {
	AccountID      uint64 `json:"account_id" gorm:"primaryKey"`
	DocumentNumber string `json:"document_number" gorm:"uniqueIndex"`
}
