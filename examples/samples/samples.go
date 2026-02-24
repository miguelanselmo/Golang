package main

import (
	"fmt"
)

type Samples struct {
	x int
}

func (s Samples) changeValue(x int) {
	x = 7
	fmt.Println("The value of x is:", x)
	s.x = x
}

func (s *Samples) changeValue2(x *int) {
	*x = 7
	fmt.Println("The value of x is:", *x)
	(*s).x = *x
}

func main() {
	x := 5
	s := Samples{}
	s.changeValue(x)
	fmt.Println("The value of x is:", x)
	fmt.Println("The value of s.x is:", s.x)

	s.changeValue2(&x)
	fmt.Println("The value of x is:", x)
	fmt.Println("The value of s.x is:", s.x)
	//samples2.Print()
	/*
		samples2.MapShow()
		result := samples2.AggSumShow()
		fmt.Println("The result of AggSumShow is:", result)
	*/
}
