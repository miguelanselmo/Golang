
package main

import "fmt"

func main() {

	var i interface{} = 0
	switch i.(type) {
		case int: fmt.Println("int")
		case int: fmt.Println("string")
		default: fmt.Println("unknowed")
	}
}