package dto

type AccountCreateRequestDTO struct {
	DocumentNumber string `json:"document_number" validate:"numeric,cpf"`
}

type AccountCreateResponseDTO struct {
	AccountID      uint64 `json:"account_id"`
	DocumentNumber string `json:"document_number"`
}

type AccountGetResponseDTO struct {
	AccountID      uint64 `json:"account_id"`
	DocumentNumber string `json:"document_number"`
}
