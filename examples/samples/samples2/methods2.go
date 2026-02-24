package samples2

import "fmt"

var globalVar = "I am a global variable"

func printMessage(msg string) {
	fmt.Println("Message:", msg)
}

func Print() {
	fmt.Println("This is a public Print function.")
}
