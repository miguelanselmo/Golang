package main

import (
	"go-auth-web/controllers"
	"go-auth-web/repository"
	"log"
	"net/http"
	"os"
)

func main() {
	log := log.Logger{}
	log.SetOutput(os.Stdout)
	repo := repository.New(&log)
	ctrl := controllers.New(repo, &log)

	http.HandleFunc("/", ctrl.AuthController)
	http.ListenAndServe(":8080", nil)
}
