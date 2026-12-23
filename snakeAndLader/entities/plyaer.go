package entities

type Player struct {
	name     string
	color    string
	position int
}

func NewPlayer(name string, color string) Player {
	return Player{
		name:     name,
		color:    color,
		position: 1,
	}
}

func (p *Player) GetPosition() int {
	return p.position
}

func (p *Player) UpdatePosition(newPos int) {
	p.position = newPos
}
