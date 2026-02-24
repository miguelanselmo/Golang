package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/", home)
	http.ListenAndServe(":8080", nil)
}

func home(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log.Println("Inicou request")
	defer log.Println("Finalizou request")
	select {
	case <-time.After(time.Second * 5):
		log.Println("Request processado com sucesso")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Request processado com sucesso"))
	case <-ctx.Done():
		log.Println("Request cancelado")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Request cancelado"))
	}
}
