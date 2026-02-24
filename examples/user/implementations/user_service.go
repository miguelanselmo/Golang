package user

import (
	ui "examples/user/interface"
)

type UserService[I, O UserDTO] struct {
	dto  UserDTO
	repo ui.UserRepo[I, O]
}

func NewUserService(repo ui.UserRepo[UserDTO, UserDTO]) *UserService[UserDTO, UserDTO] {
	return &UserService[UserDTO, UserDTO]{repo: repo}
}

func (us *UserService[I, O]) ListUsers() (*[]O, error) {
	return us.repo.List()
}

func (us *UserService[I, O]) GetUser(id string) (*O, error) {
	return us.repo.Get(id)
}

func (us *UserService[I, O]) CreateUser(user *I) error {
	return us.repo.Create(user)
}

func (us *UserService[I, O]) UpdateUser(user *I) error {
	return us.repo.Update(user)
}
func (us *UserService[I, O]) DeleteUser(id string) error {
	return us.repo.Delete(id)
}

/*
type InMemoryUserService struct {
	users map[string]*User
}

func NewInMemoryUserService() *InMemoryUserService {
	return &InMemoryUserService{
		users: make(map[string]*User),
	}
}
*/
