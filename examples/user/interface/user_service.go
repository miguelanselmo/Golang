package user_interface

type UserService[I, O any] interface {
	GetUser(string) (*O, error)
	CreateUser(user *I) error
	UpdateUser(user *I) error
	DeleteUser(string) error
}
