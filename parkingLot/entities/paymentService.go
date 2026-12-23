package entities

import (
	"errors"
	"parkinglot/entities/paymentMethods"
)

type PaymentMethod string

const (
	PaymentMethodCash PaymentMethod = "CASH"
	PaymentMethodCard PaymentMethod = "CARD"
	PaymentMethodUPI  PaymentMethod = "UPI"
)

// PaymentService that connect payment services to the parking lot system
type PaymentService interface {
	ProcessPayment(amount float64, method PaymentMethod) error
}

type paymentStarter struct {
	processors map[PaymentMethod]PaymentProcessor
}

func (p *paymentStarter) ProcessPayment(amount float64, method PaymentMethod) error {
	processor, exist := p.processors[method]
	if !exist {
		return errors.New("unsupported Payment type")
	}

	return processor.Pay(amount)
}

// interface connectedingh payment services to paymentmethods
type PaymentProcessor interface {
	Pay(amount float64) error
}

func NewPaymentService() PaymentService {
	return &paymentStarter{
		processors: map[PaymentMethod]PaymentProcessor{
			PaymentMethodCash: paymentMethods.Cash{},
			PaymentMethodCard: paymentMethods.Card{},
			PaymentMethodUPI:  paymentMethods.UPI{},
		},
	}
}
