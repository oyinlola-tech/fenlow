package b2

import (
	"regexp"

	"fenlow/backend/internal/storage/providers/s3"
)

var regionPattern = regexp.MustCompile(`^[a-z]{2}-[a-z]+-[0-9]{3}$`)

func New(region, bucket, access, secret string) (*s3.Client, error) {
	if !regionPattern.MatchString(region) {
		return nil, s3.ErrInvalid
	}
	return s3.New("https://s3."+region+".backblazeb2.com", region, bucket, access, secret)
}
