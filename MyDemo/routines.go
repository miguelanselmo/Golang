package main

import (
	"fmt"
	"sync"
)

var wg = sync.WaitGroup{}
var m = sync.RWMutex{}

func main() {
	//go sayHello()
	var counter = 0
	//var msg = "Hello"
	//wg.Add(2)
	/*
		go func(msg string) {
			m.RLock()
			fmt.Println(msg)
			m.RUnlock()
			wg.Done()
		}(msg)
	*/
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go inc(&counter)
		go sayHello(counter)
	}
	wg.Wait()

	fmt.Println("--------------------------------------")
	counter = 0
	for i := 0; i < 10; i++ {
		inc2(&counter)
		sayHello2(counter)
	}
}

func sayHello(n int) {
	m.Lock()
	fmt.Printf("Hello %v\n", n)
	m.Unlock()
	wg.Done()
}

func inc(n *int) {
	m.Lock()
	(*n) += 1
	fmt.Printf("=> %v\n", *n)
	m.Unlock()
	wg.Done()
}

func sayHello2(n int) {
	fmt.Printf("Hello %v\n", n)
}

func inc2(n *int) {
	(*n) += 1
	fmt.Printf("=> %v\n", *n)
}
