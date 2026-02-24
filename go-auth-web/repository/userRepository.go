package repository

import (
	models "go-auth-web/models"
	"log"

	"golang.org/x/crypto/bcrypt"
)

var userRepo = map[string]models.UserModel{}

type RepositorySrvc struct {
	log *log.Logger
}

func New(log *log.Logger) *RepositorySrvc {
	userRepo = map[string]models.UserModel{}
	return &RepositorySrvc{log: log}
}

type UserRepositoryImpl interface {
	GetUser(email string) (models.UserModel, error)
	CreateUser(user models.UserModel) error
}

func (*RepositorySrvc) CreateUser(user models.UserModel) {
	passwordHash, err := getPasswordHash(user.Password)
	if err != nil {
		log.Fatalln(err)
		panic(err)
	}
	userRepo[user.Email] = models.UserModel{
		Email:    user.Email,
		Password: passwordHash,
	}
	log.Println("User created")
	log.Println("DB: ", userRepo)
}

func (*RepositorySrvc) GetUser(user models.UserModel) (models.UserModel, bool) {
	user, ok := userRepo[user.Email]
	return user, ok
}

func getPasswordHash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 0)
	return string(hash), err
}
