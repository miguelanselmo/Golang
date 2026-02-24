package main

import (
	"examples/decorators/mydecorator"
	"fmt"
)

func main() {
	var myCoffee mydecorator.Coffe = mydecorator.SimpleCoffee{}
	fmt.Printf("%s: $%.2f\n", myCoffee.Description(), myCoffee.Cost())
	myCoffee = mydecorator.MilkDecorator{Coffee: myCoffee}
	fmt.Printf("%s: $%.2f\n", myCoffee.Description(), myCoffee.Cost())
	myCoffee = mydecorator.SugarDecorator{Coffee: myCoffee}
	fmt.Printf("%s: $%.2f\n", myCoffee.Description(), myCoffee.Cost())
}
