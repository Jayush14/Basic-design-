package entities

import "fmt"

type Snake struct {
	start int
	end   int
}

func NewSnake(start int, end int) (Snake, error) {
	if end >= start {
		return Snake{}, fmt.Errorf("end should be less than start for snake")
	}
	return Snake{
		start: start,
		end:   end,
	}, nil
}

func (s *Snake) Cut(p *Player) {
	p.UpdatePosition(s.end)
}
