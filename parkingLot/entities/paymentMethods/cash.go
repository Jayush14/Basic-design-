package paymentMethods

import "fmt"

type Cash struct{}

func (c Cash) Pay(amount float64) error {
	fmt.Println("paying Cash Rs.", amount)
	return nil
}
