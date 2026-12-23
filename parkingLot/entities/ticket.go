package entities

import "time"

type TicketStatus string

const (
	TicketActive TicketStatus = "ACTIVE"
	TicketClosed TicketStatus = "CLOSED"
)

type PaymentStatus string

const (
	PaymentPending    PaymentStatus = "PENDING"
	PaymentDone       PaymentStatus = "DONE"
	PaymentInProgress PaymentStatus = "IN_PROGRESS"
	PaymentFailed     PaymentStatus = "FAILED"
)

type Ticket struct {
	id            string
	spotId        int
	vehicleNumber string
	entryTime     time.Time
	exitTime      time.Time
	paymentStatus PaymentStatus
	status        TicketStatus
}

func (t Ticket) CreateTicket(spotId int, vehicleNumber string) Ticket {
	return Ticket{
		id:            "TICKET_1",
		spotId:        spotId,
		vehicleNumber: vehicleNumber,
		entryTime:     time.Now(),
		paymentStatus: PaymentPending,
		status:        TicketActive,
	}
}

func (t *Ticket) UpdatePaymentStatus(status PaymentStatus) {
	t.paymentStatus = status
}

func (t *Ticket) CloseTicket() {
	t.status = TicketClosed
}

func (t *Ticket) EnterExit() {
	t.exitTime = time.Now()
}
