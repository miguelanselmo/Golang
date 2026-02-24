package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	//mu := sync.Mutex{}
	once := sync.Once{}

	load := func() {
		fmt.Println("Run only once initialization function")
	}

	wg.Add(10)
	//flag := false
	for i := 0; i < 10; i++ {
		go func() {
			defer wg.Done()
			once.Do(load)
			//TODO: modify so that load function gets called only once.
			/*mu.Lock()
			if !flag {
				load()
				flag = true
			}
			mu.Unlock()*/
		}()
	}
	wg.Wait()
}
