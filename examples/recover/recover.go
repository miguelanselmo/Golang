package main

import (
	"sync"
)

var wg = sync.WaitGroup{}

func processInput(input string) {
	defer func() {
		if r := recover(); r != nil {
			println("Recovered from panic:", r.(string))
		}
	}()
	defer wg.Done()

	// Simulate processing that may cause a panic
	if input == "panic" {
		panic("simulated panic for input: " + input)
	}
	println("Processed input:", input)
}

func main() {
	inputs := []string{"data1", "data2", "panic", "data3"}

	wg.Add(len(inputs))
	for _, input := range inputs {
		go processInput(input)
	}
	wg.Wait()
	println("All inputs processed.")
}
