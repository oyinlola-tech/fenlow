package enums

type LibraryKind string

const (
	Folder     LibraryKind = "folder"
	Collection LibraryKind = "collection"
)

func (k LibraryKind) Valid() bool {
	return k == Folder || k == Collection
}

func (r Role) CanManageLibrary() bool {
	return r == Owner || r == Administrator || r == Editor
}
