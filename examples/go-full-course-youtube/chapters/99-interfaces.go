package main

import (
	"fmt"
)

type Writer interface {
	Write([]byte) (int, error)
}

type ConsoleWriter struct{}

type FileWriter struct{}

func (cw ConsoleWriter) Write(data []byte) (int, error) {
	n, err := fmt.Println("Console: ", string(data))
	return n, err
}

func (cw FileWriter) Write(data []byte) (int, error) {
	n, err := fmt.Println("File: ", string(data))
	return n, err
}

func main() {
	//var w Writer = ConsoleWriter{}
	var w Writer = FileWriter{}
	w.Write([]byte("Hello interface"))

}
