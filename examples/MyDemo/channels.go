package main

import (
	"fmt"
	"sync"
)

var wg = sync.WaitGroup{}

//var m = sync.RWMutex{}

func main() {
	ch := make(chan int, 50)
	wg.Add(1)
	go func(ch <-chan int) {
		for {
			if i, ok := <-ch; ok {
				fmt.Println(i)
			} else {
				break
			}
		}
		/*for i := range ch {
			fmt.Println(i)
		}*/
		//i := <-ch
		//fmt.Println(i)
		wg.Done()
	}(ch)
	wg.Add(1)
	go func(ch chan<- int) {
		ch <- 42
		ch <- 27
		close(ch)
		wg.Done()
	}(ch)
	wg.Wait()
}
