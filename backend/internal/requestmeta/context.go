package requestmeta

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Source string

const (
	Web             Source = "web"
	Mobile          Source = "mobile"
	Desktop         Source = "desktop"
	AdminDesktop    Source = "admin_desktop"
	PublicClient    Source = "public_client"
	InternalService Source = "internal_service"
)

func (s Source) Valid() bool {
	switch s {
	case Web, Mobile, Desktop, AdminDesktop, PublicClient, InternalService:
		return true
	}
	return false
}

type Request struct {
	ID                 string
	Source             Source
	Version            string
	Platform           string
	Installation       string
	Origin             string
	Hostname           string
	Started            time.Time
	Actor              uuid.UUID
	Workspace          uuid.UUID
	Decision           string
	Action             string
	Challenge          string
	ChallengeReason    string
	HostnameValidation string
	RateLimit          string
	Abuse              string
	AuthOutcome        string
}

type key struct{}

func With(ctx context.Context, request *Request) context.Context {
	return context.WithValue(ctx, key{}, request)
}

func From(ctx context.Context) *Request {
	request, _ := ctx.Value(key{}).(*Request)
	return request
}

func Authenticated(ctx context.Context, id uuid.UUID) {
	if request := From(ctx); request != nil {
		request.Actor = id
		request.AuthOutcome = "authenticated"
	}
}

func (r *Request) VerifiedNative() bool {
	if r == nil || (r.Source != Mobile && r.Source != Desktop) || r.Challenge != "passed" {
		return false
	}
	switch r.Decision {
	case "native_attestation", "ios_app_attest", "android_integrity":
		return true
	}
	return false
}
