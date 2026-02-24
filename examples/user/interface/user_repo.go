package user_interface

type UserRepo[I, O any] interface {
	Get(string) (*O, error)
	List() (*[]O, error)
	Create(user *I) error
	Update(user *I) error
	Delete(string) error
}
