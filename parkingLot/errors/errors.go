package defineErrors

import "errors"

var (
	ErrNoAvailableSpot       = errors.New("no avaliable spot")
	ErrVehichleAlredyParked  = errors.New("vehicle already parked")
	ErrInvalidTicket         = errors.New("invalid ticket")
	ErrExitAlreadyInProgress = errors.New("exit already in progress")
	ErrPaymentFailed         = errors.New("payment failed")
	ErrUnsupportedPayment    = errors.New("unsupported payment method")
	ErrSpotNotFound          = errors.New("Spot not found")
)
