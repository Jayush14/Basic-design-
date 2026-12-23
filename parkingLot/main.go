package main

import (
	"fmt"
	"parkinglot/entities"
)

func main() {
	spot1 := entities.NewSpot(1, entities.Compat)
	spot2 := entities.NewSpot(2, entities.Large)
	floor := entities.NewFloor(1, []entities.Spot{*spot1, *spot2})

	parkinglot := entities.NewParkingLot([]entities.Floor{*floor}, entities.NewFeeCalculator(), entities.NewPaymentService())

	vehicle1 := entities.NewVehicle("ABC123", entities.VehicleTypeCar)
	vehicle2 := entities.NewVehicle("XYZ789", entities.VehicleTypeBike)
	vehicle3 := entities.NewVehicle("EV456", entities.VehicleTypeElectricCar)
	ticket1, err := parkinglot.ProcessEntry(*vehicle1)
	if err != nil {
		fmt.Println("Error processing entry:", err, "Vehicle type:", vehicle1.GetVehicleType())

	}
	ticket2, err := parkinglot.ProcessEntry(*vehicle2)
	if err != nil {
		fmt.Println("Error processing entry:", err, "Vehicle type:", vehicle2.GetVehicleType())

	}
	ticket3, err := parkinglot.ProcessEntry(*vehicle3)
	if err != nil {
		fmt.Println("Error processing entry:", err, "Vehicle type:", vehicle3.GetVehicleType())

	}

	fmt.Println("Ticket issued:", ticket1)
	fmt.Println("Ticket issued:", ticket2)
	fmt.Println("Ticket issued:", ticket3)

	ticket, err := parkinglot.ProcessExit(ticket1, entities.PaymentMethodCash)
	if err != nil {
		fmt.Println("Error processing exit:", err)
	}

	fmt.Println("Vehicle exited successfully.", ticket)
}
