package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	/*
		wr, err := io.Copy(os.Stdout, f)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		fmt.Println("Size:", wr)
	*/
	flw := fileLogWriter{}
	_, err = io.Copy(flw, f)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

type fileLogWriter struct{}

func (fileLogWriter) Write(bs []byte) (int, error) {
	fmt.Println(string(bs))
	return len(bs), nil
}
