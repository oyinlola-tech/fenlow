package constants

import "time"

const (
	StaffSessionDuration  = time.Hour
	StaffInviteDuration   = 24 * time.Hour
	StaffMFAPeriod        = 30 * time.Second
	StaffMFASecretBytes   = 20
	StaffReasonMinLength  = 10
	StaffReasonMaxLength  = 500
	StaffSearchMaxLength  = 120
	StaffConfirmAction    = "CONFIRM"
	StaffBootstrapConfirm = "CREATE_INITIAL_SUPER_ADMIN"
)

const (
	UsersRead           = "users.read"
	WorkspacesRead      = "workspaces.read"
	AdminsRead          = "admins.read"
	AdminsManage        = "admins.manage"
	SuperAdminsCreate   = "super_admins.create"
	SuperAdminsManage   = "super_admins.manage"
	AuditRead           = "audit.read"
	RequestsRead        = "security.requests.read"
	RequestsIdentifiers = "security.requests.identifiers"
	OperationsRead      = "operations.read"
)

const (
	SupportAccess          = "support.access_customer_view"
	SupportSessionDuration = 15 * time.Minute
)

const (
	SupportRead          = "support.read"
	SupportRespond       = "support.respond"
	SupportNoteMaxLength = 2000
)

const (
	TrialsRead    = "trials.read"
	TrialsManage  = "trials.manage"
	BillingRead   = "billing.read"
	BillingManage = "billing.manage"
)
