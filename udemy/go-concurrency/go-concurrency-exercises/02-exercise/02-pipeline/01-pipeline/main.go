package main

import "fmt"

// TODO: Build a Pipeline
// generator() -> square() -> print

// generator - convertes a list of integers to a channel
func generator(nums ...int) <-chan int {
	out := make(chan int)
	//defer close(out)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

// square - receive on inbound channel
// square the number
// output on outbound channel
func square(in <-chan int) <-chan int {
	out := make(chan int)
	//defer close(out)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

func print(in <-chan int) {
	for n := range in {
		fmt.Println(n)
	}
}

func main() {
	// set up the pipeline
	ch1 := generator(1, 2)
	ch2 := square(ch1)
	print(ch2)
	// run the last stage of pipeline
	// receive the values from square stage
	// print each one, until channel is closed.

}
