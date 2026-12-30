package dtos

type StaffPermissionsRequest struct {
	Permissions []string   `json:"permissions"`
	Proof       StaffProof `json:"proof"`
}

type StaffSupportRequest struct {
	WorkspaceID string     `json:"workspaceId"`
	Proof       StaffProof `json:"proof"`
}

type StaffSupportNoteRequest struct {
	Body string `json:"body"`
}
