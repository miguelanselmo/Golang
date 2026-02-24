package samples2

import "fmt"

func MapShow() {
	elem := map[string]int{
		"one":   1,
		"two":   2,
		"three": 3,
	}
	for key, value := range elem {
		fmt.Printf("%s: %d\n", key, value)
	}
	delete(elem, "two")
	fmt.Println("After deletion:")
	for key, value := range elem {
		fmt.Printf("%s: %d\n", key, value)
	}
	value, exists := elem["three"]
	if exists {
		fmt.Printf("Key 'three' exists with value: %d\n", value)
	} else {
		fmt.Println("Key 'three' does not exist.")
	}
	elem["four"] = 4
	fmt.Println("After adding 'four':")
	for key, value := range elem {
		fmt.Printf("%s: %d\n", key, value)
	}
}
