package dtos

type StaffLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

type StaffEnrollmentRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

type StaffProof struct {
	Password     string `json:"password"`
	Code         string `json:"code"`
	Reason       string `json:"reason"`
	Confirmation string `json:"confirmation"`
}

type StaffInviteRequest struct {
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	Permissions []string   `json:"permissions"`
	Proof       StaffProof `json:"proof"`
}
