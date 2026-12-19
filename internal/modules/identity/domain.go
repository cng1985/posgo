package identity

type IdentityCreateRequest struct {
	Name, Password string
	Admin          bool
}
type IdentityToggleRequest struct{ ID int }
