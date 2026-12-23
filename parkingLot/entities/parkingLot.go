package entities

import (
	"errors"
	defineErrors "parkinglot/errors"
	"sync"
)

type ParkingLot struct {
	listFloor      []Floor
	feeCalculator  FeeCalculator
	paymentService PaymentService
	activeTickets  map[string]*Ticket
	mutex          sync.Mutex
}

func NewParkingLot(listFloor []Floor, feeCalculator FeeCalculator, paymentService PaymentService) *ParkingLot {
	return &ParkingLot{
		listFloor:      listFloor,
		feeCalculator:  feeCalculator,
		paymentService: paymentService,
		activeTickets:  make(map[string]*Ticket),
		mutex:          sync.Mutex{},
	}
}

func (p *ParkingLot) ProcessEntry(vehicle Vehicle) (Ticket, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	_, exist := p.activeTickets[vehicle.number]
	if exist {
		return Ticket{}, defineErrors.ErrVehichleAlredyParked
	}

	spot, err := p.getSpot(vehicle)
	if err != nil {
		return Ticket{}, err
	}
	spot.ReserveSpot()
	ticket := Ticket{}.CreateTicket(spot.id, vehicle.number)
	p.activeTickets[vehicle.number] = &ticket
	return ticket, nil
}

func (p *ParkingLot) getSpot(vehicle Vehicle) (*Spot, error) {
	for floorIndex := range p.listFloor {
		spot, err := p.listFloor[floorIndex].GetSpot(vehicle)
		if err == nil {
			return spot, nil
		}
	}

	return nil, defineErrors.ErrNoAvailableSpot
}

func (p *ParkingLot) getSpotById(spotID int) (*Spot, error) {
	for floorIndex := range p.listFloor {
		floor := &p.listFloor[floorIndex]

		for spotIndex := range floor.listSpots {
			spot := &floor.listSpots[spotIndex]

			if spot.id == spotID {
				return spot, nil
			}
		}
	}

	return nil, defineErrors.ErrSpotNotFound
}
func (p *ParkingLot) startExit(ticket Ticket) (float64, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	ticketPtr, ok := p.activeTickets[ticket.vehicleNumber]
	if !ok {
		return 0, defineErrors.ErrInvalidTicket
	}

	if ticketPtr.spotId != ticket.spotId ||
		ticketPtr.vehicleNumber != ticket.vehicleNumber ||
		ticketPtr.status != TicketActive {
		return 0, defineErrors.ErrInvalidTicket
	}

	if ticketPtr.paymentStatus != PaymentPending &&
		ticketPtr.paymentStatus != PaymentFailed {
		return 0, defineErrors.ErrExitAlreadyInProgress
	}

	if _, err := p.getSpotById(ticketPtr.spotId); err != nil {
		return 0, err
	}

	ticketPtr.EnterExit()
	fee, err := p.feeCalculator.CalculateFee(*ticketPtr)
	if err != nil {
		return 0, err
	}

	ticketPtr.UpdatePaymentStatus(PaymentInProgress)

	return fee, nil
}

func (p *ParkingLot) finishExit(ticket Ticket) (Ticket, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	ticketPtr, ok := p.activeTickets[ticket.vehicleNumber]
	if !ok {
		return Ticket{}, defineErrors.ErrInvalidTicket
	}

	if ticketPtr.spotId != ticket.spotId ||
		ticketPtr.vehicleNumber != ticket.vehicleNumber ||
		ticketPtr.paymentStatus != PaymentInProgress ||
		ticketPtr.status != TicketActive {
		return Ticket{}, defineErrors.ErrInvalidTicket
	}

	spot, err := p.getSpotById(ticket.spotId)
	if err != nil {
		return Ticket{}, err
	}

	spot.FreeSpot()
	ticketPtr.UpdatePaymentStatus(PaymentDone)
	ticketPtr.CloseTicket()
	delete(p.activeTickets, ticket.vehicleNumber)

	return *ticketPtr, nil
}

func (p *ParkingLot) failExit(ticket Ticket) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	ticketPtr, ok := p.activeTickets[ticket.vehicleNumber]
	if !ok {
		return defineErrors.ErrInvalidTicket
	}

	if ticketPtr.spotId != ticket.spotId ||
		ticketPtr.vehicleNumber != ticket.vehicleNumber ||
		ticketPtr.paymentStatus != PaymentInProgress ||
		ticketPtr.status != TicketActive {
		return defineErrors.ErrInvalidTicket
	}

	ticketPtr.UpdatePaymentStatus(PaymentFailed)
	return nil
}

func (p *ParkingLot) ProcessExit(ticket Ticket, paymentMethod PaymentMethod) (Ticket, error) {
	fee, err := p.startExit(ticket)
	if err != nil {
		return ticket, err
	}

	err = p.paymentService.ProcessPayment(fee, paymentMethod)
	if err != nil {
		if failErr := p.failExit(ticket); failErr != nil {
			return ticket, errors.Join(err, failErr)
		}
		return ticket, err
	}

	ticket, err = p.finishExit(ticket)
	if err != nil {
		return ticket, err
	}

	return ticket, nil
}
