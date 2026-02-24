package main

import "net/http"

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, World!"))
}

func GoodbyeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Goodbye, World!"))
}

func main() {
	http.HandleFunc("/hello", HelloHandler)
	http.HandleFunc("/goodbye", GoodbyeHandler)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
