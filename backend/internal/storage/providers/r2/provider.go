package r2

import (
	"regexp"

	"fenlow/backend/internal/storage/providers/s3"
)

var accountPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

func New(account, bucket, access, secret string) (*s3.Client, error) {
	if !accountPattern.MatchString(account) {
		return nil, s3.ErrInvalid
	}
	return s3.New("https://"+account+".r2.cloudflarestorage.com", "auto", bucket, access, secret)
}
