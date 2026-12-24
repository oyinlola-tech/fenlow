package jobs

type MaintenanceTask string

const (
	TrialMaintenance   MaintenanceTask = "trials"
	StorageCleanup     MaintenanceTask = "storage_cleanup"
	ArchiveCleanup     MaintenanceTask = "archive_cleanup"
	AuditRetention     MaintenanceTask = "audit_retention"
)

type MaintenanceArgs struct {
	Task MaintenanceTask `json:"task"`
}

func (MaintenanceArgs) Kind() string { return "fenlow_maintenance" }
