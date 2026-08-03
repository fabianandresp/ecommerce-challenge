package payment

import (
	"fmt"
	"time"
)

type Result struct {
	Approved      bool
	TransactionID string
	Message       string
}

type Service interface {
	Process(amountCents int64) Result
}

type service struct{}

func NewService() Service {
	return &service{}
}

func (s *service) Process(amountCents int64) Result {
	transactionID := fmt.Sprintf(
		"PAY-%d",
		time.Now().UnixNano(),
	)

	return Result{
		Approved:      true,
		TransactionID: transactionID,
		Message:       "Payment approved",
	}
}
