package enums

type StorageProvider string

const (
	StorageR2 StorageProvider = "r2"
	StorageB2 StorageProvider = "b2"
)

func (p StorageProvider) Valid() bool {
	return p == StorageR2 || p == StorageB2
}

func (r Role) CanUpload() bool {
	return r == Owner || r == Administrator || r == Editor || r == Contributor
}
