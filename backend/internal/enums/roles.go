package enums

type Role string

const (
	Owner         Role = "owner"
	Administrator Role = "administrator"
	Editor        Role = "editor"
	Contributor   Role = "contributor"
	Viewer        Role = "viewer"
)

func (r Role) CanInvite() bool { return r == Owner || r == Administrator }
func (r Role) Invitable() bool {
	return r == Administrator || r == Editor || r == Contributor || r == Viewer
}
