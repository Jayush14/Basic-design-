package entities

type Player struct {
	name  string
	color string
}

func NewPlayer(name string, color string) Player {
	return Player{
		name:  name,
		color: color,
	}
}
