package jobs

type StorageReconciliationArgs struct{}

func (StorageReconciliationArgs) Kind() string { return "storage_reconciliation" }
