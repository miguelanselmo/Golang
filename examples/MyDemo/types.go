package main

import "fmt"

type book string
type books []string

func (bk book) printTitle() {
	fmt.Println(bk)
}

func (bks books) printValue() {
	for _, b := range bks {
		fmt.Println(b)
	}
}

//***************************************
func main() {
	var b book = "Harry Potter"
	b.printTitle()

	var bs books = books{"xxxxx", "yyyyy"}
	bs.printValue()
	//************************
	jim := person{
		firstName: "Jim",
		lastName:  "Party",
		contactInfo: contactInfo{
			email:   "jim@gmail.com",
			zipCode: 94000,
		},
	}
	jim.print()
	jim.updateName("jimmy")
	jim.print()

}

//**********************
type contactInfo struct {
	email   string
	zipCode int
}

type person struct {
	firstName string
	lastName  string
	contactInfo
}

func (pointerToPerson *person) updateName(newFirstName string) {
	(*pointerToPerson).firstName = newFirstName
}

func (p person) print() {
	fmt.Printf("%+v\n\r", p)
}
