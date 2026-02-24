package main

import (
	"examples/routines/routines_chan"
	"fmt"
	"sync"
	"time"
)

func Countdown(count int, intervalTime int) {
	for i := count; i > 0; i-- {
		fmt.Println("Countdown:", i)
		time.Sleep(time.Duration(intervalTime) * time.Millisecond)
	}
}

func Countup(count int, intervalTime int) {
	for i := 1; i <= count; i++ {
		fmt.Println("Countup:", i)
		time.Sleep(time.Duration(intervalTime) * time.Millisecond)
	}
}

/*
func main() {
	fmt.Println("Starting Routines")
	WaitGroup := make(chan bool)
	go func() {
		Countdown(10, 500)
		WaitGroup <- true
	}()
	go func() {
		Countup(10, 300)
		WaitGroup <- true
	}()
	<-WaitGroup
	<-WaitGroup
	fmt.Println("Routines Completed")
}
*/

var wg sync.WaitGroup

func main() {
	/*fmt.Println("Starting Routines")
	wg.Add(2)
	go func() {
		defer wg.Done()
		Countdown(10, 500)
	}()
	go func() {
		defer wg.Done()
		Countup(10, 300)

	}()
	wg.Wait()
	fmt.Println("Routines Completed")*/
	fmt.Println("Starting Routines with Channels")
	routines_chan.SendTest()

}
