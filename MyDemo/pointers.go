package main

import "fmt"

func sum(values ...int) (result int, err error) {
	fmt.Println(values)
	for _, v := range values {
		result += v
	}
	return result, err
}

func main() {
	var a int = 42
	var b *int
	b = &a
	a = 43
	fmt.Printf("a: %v; b: %v\n", a, *b)

	res, err := sum(1, 2, 3, 4, 5)
	fmt.Printf("%v, %v\n", res, err)

	var sum2 func(values ...int) (result int, err error)
	sum2 = func(values ...int) (result int, err error) {
		fmt.Println(values)
		for _, v := range values {
			result += v
		}
		return result, err
	}
	res2, err2 := sum2(1, 2, 3, 4, 5)
	fmt.Printf("%v, %v\n", res2, err2)
}
