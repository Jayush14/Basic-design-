package main

import "fmt"

type Symbol string

const (
	X_symbol Symbol = "X"
	O_symbol Symbol = "O"
	Empty    Symbol = " "
)

type GameStatus string

const (
	In_Progress GameStatus = "in Progress"
	X_winner    GameStatus = "x winner"
	O_winner    GameStatus = "O winner"
	Draw        GameStatus = "draw"
)

// Player
type Player struct {
	name   string
	Symbol Symbol
}

func newPlayer(name string, symbol Symbol) Player {
	return Player{name: name, Symbol: symbol}

}

// Cell
type Cell struct {
	symbol Symbol
}

func newCell() Cell {
	return Cell{symbol: Empty}
}

func (this *Cell) isEmpty() bool {
	if this.symbol == Empty {
		return true
	}
	return false
}

// Board
type Board struct {
	grid [][]Cell
	size int
}

func newBoard(size int) Board {
	// create N*N grid
	newGrid := make([][]Cell, size)
	for row := range newGrid {
		newGrid[row] = make([]Cell, size)
	}
	// start with Empty
	for row := range newGrid {
		for col := range newGrid[row] {
			newGrid[row][col] = newCell()
		}
	}

	return Board{grid: newGrid, size: size}
}

func (this *Board) placeSymbol(row, col int, symbol Symbol) error {
	if row < 0 || row >= this.size || col < 0 || col >= this.size {
		return fmt.Errorf("invalid row or column; board size is %d", this.size)
	}
	if !this.isCellEmpty(row, col) {
		return fmt.Errorf("this cell is already occupied")
	}

	this.grid[row][col].symbol = symbol
	return nil
}

func (this Board) isFull() bool {
	for row := range this.grid {
		for col := range this.grid[row] {
			if this.grid[row][col].isEmpty() {
				return false
			}
		}
	}
	return true
}

func (this Board) isCellEmpty(row int, col int) bool {
	return this.grid[row][col].isEmpty()
}

func (this Board) isSameCellSymbol(row int, col int, symbol Symbol) bool {
	return this.grid[row][col].symbol == symbol
}

func (this Board) PrintGrid() {
	for row := range this.grid {
		for col := range this.grid[row] {
			fmt.Print(this.grid[row][col].symbol, " ")
		}
		fmt.Println()
	}
}

//Game
type Game struct {
	players           []Player
	board             Board
	gameStatus        GameStatus
	currentPlyerIndex int
}

func NewGame(player1 Player, player2 Player, board Board) Game {
	return Game{
		players:           []Player{player1, player2},
		board:             board,
		gameStatus:        In_Progress,
		currentPlyerIndex: 0,
	}
}

func (this *Game) MakeMove(row int, col int) error {
	if this.gameStatus != In_Progress {
		return fmt.Errorf("Game is already End")
	}
	err := this.board.placeSymbol(row, col, this.players[this.currentPlyerIndex].Symbol)
	if err != nil {
		return err
	}

	// rows check if win
	winR := true
	winC := true
	winD1 := true
	winD2 := true
	for i := 0; i < this.board.size; i++ {
		if this.board.isCellEmpty(row, i) || !this.board.isSameCellSymbol(row, i, this.players[this.currentPlyerIndex].Symbol) {
			winR = false
		}
		if this.board.isCellEmpty(i, col) || !this.board.isSameCellSymbol(i, col, this.players[this.currentPlyerIndex].Symbol) {
			winC = false
		}
		if this.board.isCellEmpty(i, i) || !this.board.isSameCellSymbol(i, i, this.players[this.currentPlyerIndex].Symbol) {
			winD1 = false
		}
		if this.board.isCellEmpty(this.board.size-1-i, i) || !this.board.isSameCellSymbol(this.board.size-i-1, i, this.players[this.currentPlyerIndex].Symbol) {
			winD2 = false
		}

	}
	if winR || winC || winD1 || winD2 {
		fmt.Println("Winner: ", this.players[this.currentPlyerIndex])
		if this.players[this.currentPlyerIndex].Symbol == X_symbol {
			this.gameStatus = X_winner
		} else {
			this.gameStatus = O_winner
		}
		return nil
	}

	if this.board.isFull() {
		this.gameStatus = Draw
		fmt.Println("Match is draw")
	}
	if this.currentPlyerIndex == 0 {
		this.currentPlyerIndex = 1
	} else {
		this.currentPlyerIndex = 0
	}
	return nil
}
