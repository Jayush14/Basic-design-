package paymentMethods

import "fmt"

type Card struct{}

func (c Card) Pay(amount float64) error {
	fmt.Println("paying with Card", amount)
	return nil
}
