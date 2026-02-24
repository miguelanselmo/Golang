package main

import "fmt"

func main() {
	ch := make(chan int)

	go func(a, b int) {
		c := a + b
		ch <- c
	}(1, 2)
	// TODO: get the value computed from goroutine
	// fmt.Printf("computed value %v\n", c)
	c, ok := <-ch
	if ok {
		fmt.Printf("computed value %v\n", c)
	} else {
		fmt.Println("Error in channel")
	}
}
