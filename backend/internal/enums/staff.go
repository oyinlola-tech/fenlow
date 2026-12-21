package enums

type StaffRole string

const (
	SuperAdmin           StaffRole = "super_admin"
	Admin                StaffRole = "admin"
	SupportAgent         StaffRole = "support_agent"
	OperationsAgent      StaffRole = "operations_agent"
	BillingAdministrator StaffRole = "billing_administrator"
	Auditor              StaffRole = "auditor"
)

func (r StaffRole) Valid() bool {
	switch r {
	case SuperAdmin, Admin, SupportAgent, OperationsAgent, BillingAdministrator, Auditor:
		return true
	default:
		return false
	}
}
