package entities

import (
	"errors"
	"math/rand"
)

type Dice struct {
	number int
}

func NewDice(number int) (Dice, error) {
	if number <= 0 {
		return Dice{}, errors.New("Dice Values should be greater than 0")
	}
	return Dice{
		number: number,
	}, nil
}

func (d Dice) Roll() int {
	return rand.Intn(d.number) + 1
}
