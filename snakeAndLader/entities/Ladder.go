package entities

import "fmt"

type Ladder struct {
	start int
	end   int
}

func NewLadder(start int, end int) (Ladder, error) {
	if end <= start {
		return Ladder{}, fmt.Errorf("end should be greater than start for ladder")
	}
	return Ladder{
		start: start,
		end:   end,
	}, nil
}

func (l *Ladder) TakeLadder(p *Player) {
	p.UpdatePosition(l.end)
}
