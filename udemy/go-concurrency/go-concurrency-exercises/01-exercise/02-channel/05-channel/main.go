package main

import "fmt"

type any interface{}

func main() {
	//TODO: create channel owner goroutine which return channel and
	// writes data into channel and
	// closes the channel when done.

	owner := func() <-chan any {
		ch := make(chan any)

		go func() {
			defer close(ch)
			for i := 0; i < 10; i++ {
				ch <- [2]string{"hi", "hello"}
			}
		}()
		return ch
	}

	consumer := func(ch <-chan any) {
		// read values from channel
		for v := range ch {
			fmt.Printf("Received: %v\n", v)
		}
		fmt.Println("Done receiving!")
	}

	ch := owner()
	consumer(ch)
}
