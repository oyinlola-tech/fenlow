package dtos

type RegisterRequest struct {
	TurnstileToken string `json:"turnstileToken"`
	Email          string `json:"email"`
	Name           string `json:"name"`
	Password       string `json:"password"`
}
type LoginRequest struct {
	Code           string `json:"code"`
	TurnstileToken string `json:"turnstileToken"`
	Email          string `json:"email"`
	Password       string `json:"password"`
}
type TokenRequest struct {
	TurnstileToken string `json:"turnstileToken"`
	Token          string `json:"token"`
}
type WorkspaceRequest struct {
	Name string `json:"name"`
}
type InviteRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}
