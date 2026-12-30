package payments

import "context"

type CheckoutStatus struct {
	Paid  *PaidEvent
	Ended bool
}

type CheckoutReader interface {
	ReadCheckout(context.Context, string) (CheckoutStatus, error)
}
