package main

import "fmt"

func main() {
	fmt.Println("Hello World")

	a := [...]int{1, 2, 3}
	a[2] = 4
	fmt.Println(a)

	b := []int{1, 2, 3}
	b = append(b, 4) //b[3] = 4
	fmt.Printf("%v Len: %v\n", b, len(b))

	c := make([]int, 3, 10)
	c = b
	c = append(c, 5)
	fmt.Printf("%v Len: %v Cap: %v\n", c, len(c), cap((c)))

	status := map[string]int{
		"open": 1,
		"done": 2,
	}
	fmt.Println(status)
	fmt.Println(status["done"])
	status["assign"] = 3
	fmt.Println(status)
	delete(status, "assign")
	fmt.Println(status)

	type Product struct {
		Id        int    `required`
		Name      string `required max:"100"`
		Suppliers []string
	}

	product := Product{
		1,
		"P1",
		[]string{"s1", "s2"},
	}
	fmt.Println(product)

	type Basket struct {
		Id    int
		Price float32
		Product
	}

	basket := Basket{
		1,
		100,
		product,
	}
	fmt.Println(basket)
}
