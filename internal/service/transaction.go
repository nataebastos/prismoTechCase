package service

type TransactionService struct {
}

func NewTransactionService() (*TransactionService, error) {
	return &TransactionService{}, nil
}
