package jobs

type PaymentReconciliationArgs struct{}

func (PaymentReconciliationArgs) Kind() string { return "payment_reconciliation" }
