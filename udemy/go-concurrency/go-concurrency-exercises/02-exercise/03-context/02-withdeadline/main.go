package main

import (
	"context"
	"fmt"
	"time"
)

type data struct {
	result string
}

func main() {

	// TODO: set deadline for goroutine to return computational result.
	deadline := time.Now().Add(time.Millisecond * 10)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	compute := func() <-chan data {
		ch := make(chan data)
		go func() {
			defer close(ch)
			deadline, ok := ctx.Deadline()
			if ok {
				if deadline.Sub(time.Now().Add(50*time.Millisecond)) < 0 {
					ch <- data{result: "timeout"}
					return
				}
			}
			// Simulate work.
			time.Sleep(50 * time.Millisecond)

			// Report result.
			ch <- data{result: "123"}
		}()
		return ch
	}

	// Wait for the work to finish. If it takes too long move on.
	ch := compute()
	d, _ := <-ch
	if d.result == "timeout" {
		fmt.Printf("work timed out\n")
	} else {
		fmt.Printf("work complete: %s\n", d)
	}

}
