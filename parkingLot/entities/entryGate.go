package entities

type EntryGate struct {
	id         int
	parkingLot *ParkingLot
}

func (e *EntryGate) park(vehicle Vehicle) (Ticket, error) {
	return e.parkingLot.ProcessEntry(vehicle)
}
