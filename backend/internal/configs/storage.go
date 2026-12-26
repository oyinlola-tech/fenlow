package configs

import (
	"os"

	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/storage/providers/b2"
	"fenlow/backend/internal/storage/providers/r2"
	"fenlow/backend/internal/storage/providers/s3"
	"fenlow/backend/internal/storage/routing"
)

func LoadStorage() (*routing.Router, error) {
	var r2Client, b2Client *s3.Client
	var err error
	if os.Getenv("R2_ACCOUNT_ID") != "" || os.Getenv("R2_BUCKET") != "" || os.Getenv("R2_ACCESS_KEY") != "" || os.Getenv("R2_SECRET_KEY") != "" {
		r2Client, err = r2.New(os.Getenv("R2_ACCOUNT_ID"), os.Getenv("R2_BUCKET"), os.Getenv("R2_ACCESS_KEY"), os.Getenv("R2_SECRET_KEY"))
		if err != nil {
			return nil, err
		}
	}
	if os.Getenv("B2_REGION") != "" || os.Getenv("B2_BUCKET") != "" || os.Getenv("B2_ACCESS_KEY") != "" || os.Getenv("B2_SECRET_KEY") != "" {
		b2Client, err = b2.New(os.Getenv("B2_REGION"), os.Getenv("B2_BUCKET"), os.Getenv("B2_ACCESS_KEY"), os.Getenv("B2_SECRET_KEY"))
		if err != nil {
			return nil, err
		}
	}
	if r2Client == nil && b2Client == nil && os.Getenv("FENLOW_STORAGE_PLACEMENT") == "" {
		return nil, nil
	}
	primary := enums.StorageProvider(os.Getenv("FENLOW_STORAGE_PLACEMENT"))
	if primary == "" {
		primary = enums.StorageR2
	}
	return routing.New(primary, r2Client, b2Client)
}
