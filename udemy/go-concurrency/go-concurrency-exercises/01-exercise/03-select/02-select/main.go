package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string, 1)

	go func() {
		time.Sleep(2 * time.Second)
		ch <- "one"
	}()

	// TODO: implement timeout for recv on channel ch
	select {
	case msg := <-ch: // receive from channel ch
		fmt.Println(msg) // print message
	//case <-time.After(1 * time.Second): // timeout
	case <-time.After(3 * time.Second): // timeout
		fmt.Println("timeout")
	}
}
