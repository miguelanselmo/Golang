package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

//curl -d Miguel localhost:8080/hi 
func main() {
	http.HandleFunc("/hi", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hellooooooooooooooooooooooooooo\n"))
		data, err := ioutil.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Oops", http.StatusBadRequest)
			return
		}
		//else {
		fmt.Fprintf(w, "Hello %s", data)
		//}
	})
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err.Error())
	}
}
