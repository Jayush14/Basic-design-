package main

import (
	"fmt"
	"snakeandlader/entities"
)

func main() {

	player1 := entities.NewPlayer("Ayush", "red")
	player2 := entities.NewPlayer("Preksha", "green")
	players := []entities.Player{
		player1,
		player2,
	}
	board := entities.NewBoard(players)

	controler, err := entities.NewControler(board, len(players))
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("starting the game with", player1, player2)
	controler.Play()
}
