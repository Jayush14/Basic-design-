package entities

type Board struct {
	cells      []Cell
	playerPos  map[Player]int
	playerList []Player
}

func NewBoard(players []Player) *Board {
	cells := make([]Cell, 100)

	for i := range cells {
		number := i + 1
		cells[i] = Cell{
			number:      number,
			distination: number,
		}
	}

	ladders := map[int]int{
		3:  22,
		8:  30,
		20: 41,
		28: 84,
		36: 44,
		51: 67,
		71: 92,
		80: 99,
	}

	snakes := map[int]int{
		17: 4,
		54: 34,
		62: 19,
		64: 60,
		87: 24,
		93: 73,
		95: 75,
		98: 79,
	}

	for source, destination := range ladders {
		cells[source-1].distination = destination
	}

	for source, destination := range snakes {
		cells[source-1].distination = destination
	}

	playerPos := make(map[Player]int)

	for _, player := range players {
		playerPos[player] = 0
	}

	return &Board{
		cells:      cells,
		playerPos:  playerPos,
		playerList: players,
	}
}

func (b *Board) playTurn(turn int, value int) (Player, bool, error) {
	player := b.playerList[turn]
	curpos := b.playerPos[player]
	target := curpos + value
	if target > 100 {
		target = curpos
	}

	if target == 0 {
		return player, false, nil
	}

	cell := b.cells[target-1]
	b.playerPos[player] = cell.distination
	if cell.distination == 100 {
		return player, true, nil
	}
	return player, false, nil
}
