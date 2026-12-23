package entities

import "errors"

type Floor struct {
	id        int
	listSpots []Spot
}

var parkingMap = map[SpotType]VehicleType{
	Compat:          VehicleTypeBike,
	Large:           VehicleTypeCar,
	ElecticCharging: VehicleTypeElectricCar,
}

func (f *Floor) GetSpot(vehicle Vehicle) (*Spot, error) {
	for i := range f.listSpots {
		spot := &f.listSpots[i]

		if spot.status == Free &&
			parkingMap[spot.spotType] == vehicle.vehicleType {
			return spot, nil
		}
	}

	return nil, errors.New("no available spot")
}

func NewFloor(id int, listSpots []Spot) *Floor {
	return &Floor{
		id:        id,
		listSpots: listSpots,
	}
}
