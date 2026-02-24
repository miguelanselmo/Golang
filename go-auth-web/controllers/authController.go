package controllers

import (
	"log"
	"net/http"

	models "go-auth-web/models"
	repository "go-auth-web/repository"
)

func signupView(ctrl *ControllerSrvc, w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "pages/signup.html")
}

func signup(ctrl *ControllerSrvc, w http.ResponseWriter, r *http.Request) {
	hasValue := r.FormValue("email")
	if hasValue == "" {
		log.Println("View Signup")
		signupView(ctrl, w, r)
	} else {
		log.Println("Ctrl Signup")
		email := r.FormValue("email")
		password := r.FormValue("password")
		newUser := models.UserModel{
			Email:    email,
			Password: password,
		}
		_, exist := ctrl.repo.GetUser(newUser)
		if exist {
			log.Println("User already exist")
			w.Write([]byte("User already exists"))
			return
		} else {
			ctrl.repo.CreateUser(newUser)
			log.Println("User created")
			w.Write([]byte("User created"))
		}
	}
}

func signinView(ctrl *ControllerSrvc, w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "pages/signin.html")
}

func signin(ctrl *ControllerSrvc, w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("signin"))
}

func logout(ctrl *ControllerSrvc, w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("logout"))
}

type ControllerSrvc struct {
	log  *log.Logger
	repo *repository.RepositorySrvc
}

func New(repo *repository.RepositorySrvc, log *log.Logger) *ControllerSrvc {
	return &ControllerSrvc{repo: repo, log: log}
}

func (ctrl *ControllerSrvc) AuthController(w http.ResponseWriter, r *http.Request) {
	log.Println("URL: ", r.URL.Path)
	switch r.URL.Path {
	case "/signup":
		signup(ctrl, w, r)
	case "/signin":
		signin(ctrl, w, r)
	case "/logout":
		logout(ctrl, w, r)
	default:
		http.NotFound(w, r)
	}
}
