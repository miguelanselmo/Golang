package main

import (
	"fmt"
)

func test(n int) {
	fmt.Println(n)
}

func test2(n int, myFunc func(int) int) {
	fmt.Println(myFunc(n))
}

func retFunc(x string) func() {
	return func() {
		fmt.Println(x)
	}
}

func main() {
	//
	x := test
	x(5)

	//
	y := func(n int) {
		fmt.Println(n)
	}
	y(5)

	//
	k := func(n int) int {
		return n * -1
	}
	fmt.Println(k(5))

	//
	s := func(n int) int {
		return n * -1
	}
	test2(5, s)

	//
	retFunc("hello")()
	p := retFunc("hello")
	p()

}
