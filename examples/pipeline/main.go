package main

import "time"

func main() {
	defer func() {
		if r := recover(); r != nil {
			println("Recovered from panic:", r.(string))
		}
	}()
	pipeline := NewPipeline[string]()
	pipeline.AddStep(Step1{})
	pipeline.AddStep(Step2{})
	pipeline.AddStep(Step3{})

	go func() {
		result := pipeline.Execute("Start1")
		println("Final result 1:", result)
	}()
	//time.Sleep(1 * time.Second)
	go func() {
		result := pipeline.Execute("Start2")
		println("Final result 2:", result)
	}()
	//time.Sleep(1 * time.Second)
	go func() {
		result := pipeline.Execute("Start3")
		println("Final result 3:", result)
	}()

	time.Sleep(5 * time.Second)
}
