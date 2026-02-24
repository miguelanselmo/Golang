package main

import "fmt"

func main() {

	var i interface{} = 0
	switch i.(type) {
	case int:
		fmt.Println("int")
	case string:
		fmt.Println("string")
	default:
		fmt.Println("unknowed")
	}

	//*****************
	var e1 Employee
	e1 = Emp(1)
	e1.PrintName("John Doe")
	fmt.Println("Employee Salary:", e1.PrintSalary(25000, 5))

	var e2 Employee2
	e2 = Emp2{id: 1, name: "John Doe", basic: 25000, tax: 5}
	e2.Print()

	//*****************
	var s1 shape
	s1 = triangle{height: 2.0, base: 1.0}
	printArea(s1)
}

// Employee is an interface for printing employee details
type Employee interface {
	PrintName(name string)
	PrintSalary(basic int, tax int) int
}

type Employee2 interface {
	Print()
}

// Emp user-defined type
type Emp2 struct {
	id    int
	name  string
	basic int
	tax   int
}

type Emp int

func (e Emp2) Print() {
	fmt.Println("Employee Id:\t", e.id)
	fmt.Println("Employee Name:\t", e.name)
	var salary = (e.basic * e.tax) / 100
	fmt.Println("Employee Salary:\t", e.basic-salary)
}

// PrintName method to print employee name
func (e Emp) PrintName(name string) {
	fmt.Println("Employee Id:\t", e)
	fmt.Println("Employee Name:\t", name)
}

// PrintSalary method to calculate employee salary
func (e Emp) PrintSalary(basic int, tax int) int {
	var salary = (basic * tax) / 100
	return basic - salary
}

//****************
type shape interface {
	getArea() float64
}

type square struct {
	sideLength float64
}

type triangle struct {
	height float64
	base   float64
}

func (s square) getArea() float64 {
	return s.sideLength * s.sideLength
}

func (t triangle) getArea() float64 {
	return t.height * t.base * 0.5
}

func printArea(s shape) {
	fmt.Println(s.getArea())
}
