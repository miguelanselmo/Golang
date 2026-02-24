package samples2

func add(a, b int) int {
	return a + b
}

func sub(a, b int) int {
	return a - b
}

func aggSum(aritemetica func(int, int) int, nums ...int) int {
	sum := 0
	for _, n := range nums {
		sum = aritemetica(sum, n)
	}
	return sum
}

func AggSumShow() int {
	return aggSum(add, 1, 2, 3, 4, 5)
}