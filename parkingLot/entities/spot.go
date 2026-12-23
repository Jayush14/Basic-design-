package entities

type SpotStatus string

const (
	Free         SpotStatus = "free"
	Occupied     SpotStatus = "occipied"
	NotInService SpotStatus = "not_in_service"
)

type SpotType string

const (
	Compat          SpotType = "compact"
	Large           SpotType = "large"
	ElecticCharging SpotType = "EV_charging"
)

type Spot struct {
	id       int
	status   SpotStatus
	spotType SpotType
}

func NewSpot(id int, spotType SpotType) *Spot {
	return &Spot{
		id:       id,
		status:   Free,
		spotType: spotType,
	}
}

func (s *Spot) ReserveSpot() {
	s.status = Occupied

}

func (s *Spot) FreeSpot() {
	s.status = Free

}
