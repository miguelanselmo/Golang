package main

import "fmt"

func main() {
	//mutable Slice
	var x []int = []int{1, 2, 3}
	y := x
	y[0] = 100
	fmt.Println(x, y)
	fmt.Println(&x[0], &y[0])
	//mutable Map
	var p map[string]int = map[string]int{"Hi": 3}
	o := p
	o["Hello"] = 100
	fmt.Println(p, o)
	//Immutable Arrays
	var q [3]int = [3]int{1, 2, 3}
	w := q
	w[0] = 100
	fmt.Println(q, w)
	//
	var s string = "Hi"
	d := s
	d = "Hello"
	fmt.Println(s, d)
}
