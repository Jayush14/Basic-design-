package entities

type VehicleType string

const (
	VehicleTypeBike        VehicleType = "BIKE"
	VehicleTypeCar         VehicleType = "CAR"
	VehicleTypeElectricCar VehicleType = "EV_CAR"
)

type Vehicle struct {
	number      string
	vehicleType VehicleType
}

func NewVehicle(number string, vehicleType VehicleType) *Vehicle {
	return &Vehicle{
		number:      number,
		vehicleType: vehicleType,
	}
}

func (v Vehicle) GetVehicleType() VehicleType {
	return v.vehicleType
}
