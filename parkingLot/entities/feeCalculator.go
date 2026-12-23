package entities

type FeeCalculator struct{}

func (f FeeCalculator) CalculateFee(ticket Ticket) (float64, error) {
	totalHours := ticket.exitTime.Sub(ticket.entryTime).Hours()
	return totalHours * 5.0, nil // Assuming Rs 5 per hour
}

func NewFeeCalculator() FeeCalculator {
	return FeeCalculator{}
}
