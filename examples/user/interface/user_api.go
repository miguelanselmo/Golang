package user_interface

type UserApi[I, O any] interface {
	GetUser(string) (*O, error)
	CreateUser(user *I) error
	UpdateUser(user *I) error
	DeleteUser(string) error
}
