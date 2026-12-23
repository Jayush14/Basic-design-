package paymentMethods

import "fmt"

type UPI struct{}

func (u UPI) Pay(amount float64) error {
	fmt.Println("paying with UPI", amount)
	return nil
}
