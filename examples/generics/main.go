package main

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

type generic_T interface {
	~int32 | ~int64 | ~float64 | ~float32
}

func SumGenerics[T generic_T](m map[string]T) T {
	var sumTotal T
	for _, v := range m {
		sumTotal += v
	}
	return sumTotal
}

func MaxGenerics[T constraints.Ordered](number1 T, number2 T) T {
	if number1 > number2 {
		return number1
	}
	return number2
}

func EqualGenerics[T comparable](number1 T, number2 T) T {
	if number1 == number2 {
		return number1
	}
	return number2
}

func main() {
	fmt.Println(SumGenerics(map[string]int64{"a": 1, "b": 2, "c": 3}))
	fmt.Println(MaxGenerics(2, 3))
}
