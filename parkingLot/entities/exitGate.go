package entities

type ExitGate struct {
	id         int
	parkingLot *ParkingLot
}

func (e *ExitGate) processExit(ticket Ticket, paymentMethod PaymentMethod) (Ticket, error) {
	closedTicket, err := e.parkingLot.ProcessExit(ticket, paymentMethod)
	return closedTicket, err
}
