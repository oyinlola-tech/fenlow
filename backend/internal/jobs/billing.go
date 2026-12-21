package jobs

type BillingMaintenanceArgs struct{}

func (BillingMaintenanceArgs) Kind() string { return "billing_maintenance" }
