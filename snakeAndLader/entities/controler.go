package entities

import "fmt"

type GameStatus string

const (
	GameIdel    GameStatus = "idel"
	GameRunning GameStatus = "running"
	GameEnd     GameStatus = "End"
)

type Controler struct {
	board       *Board
	totalPlayer int
	gameStatus  GameStatus
}

func NewControler(board *Board, totalPlayer int) (*Controler, error) {
	return &Controler{
		board:       board,
		totalPlayer: totalPlayer,
		gameStatus:  GameIdel,
	}, nil
}

func (c *Controler) Play() {
	turn := 0
	dice, _ := NewDice(6)
	for c.gameStatus != GameEnd {
		value := dice.Roll()
		player, win, err := c.board.playTurn(turn%c.totalPlayer, value)
		if err != nil {
			fmt.Println("there is error for turn ", player)
		}
		c.display(turn+1, player, value)
		if win {
			fmt.Printf("\nWe got a winner: %s!\n", player.name)
			c.gameStatus = GameEnd
		}
		turn++
	}
	fmt.Println("\nThank you for playing with us!")
}

func (c *Controler) display(turn int, player Player, value int) {
	fmt.Printf("\n--- Turn %d ---\n", turn)
	fmt.Printf("Now it's %s's turn (%s)\n", player.name, player.color)
	fmt.Printf("%s rolled a %d\n", player.name, value)
	fmt.Printf("%s is now at position %d\n", player.name, c.board.playerPos[player])
}
