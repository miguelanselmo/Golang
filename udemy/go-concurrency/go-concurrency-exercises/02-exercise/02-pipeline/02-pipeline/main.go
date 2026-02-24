// generator() -> square() -> print

package main

import (
	"fmt"
	"sync"
)

func generator(nums ...int) <-chan int {
	out := make(chan int)

	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

func merge(cs ...<-chan int) <-chan int {
	// Implement fan-in
	// merge a list of channels to a single channel
	var wg sync.WaitGroup
	wg.Add(len(cs))

	out := make(chan int)
	for _, c := range cs {
		for n := range c {
			out <- n
		}
		wg.Done()
	}
	wg.Wait()
	close(out)
	return out
}

func print(in <-chan int) {
	for n := range in {
		fmt.Println(n)
	}
}

func main() {

	in := generator(2, 3)

	// TODO: fan out square stage to run two instances.
	ch1 := square(in)
	ch2 := square(in)

	// TODO: fan in the results of square stages.
	ch3 := merge(ch1, ch2)
	print(ch3)
}
