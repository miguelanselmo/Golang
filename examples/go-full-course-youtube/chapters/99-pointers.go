package main

import "fmt"

func changeValue(str *string) {
	*str = "changed!"
}

func changeValue2(str string) string {
	str = "changed!"
	return str
}

type Point struct {
	x int32
	y int32
}

type Circle struct {
	radius float64
	center Point
}

func changeX(pt *Point) {
	pt.x = 100
}

func (c *Circle) setX(x int32) {
	c.center.x = x
}

func main() {
	toChange := "hello"
	fmt.Println(toChange)
	changeValue(&toChange)
	fmt.Println(toChange)
	fmt.Println(changeValue2(toChange))

	//
	p1 := &Point{y: 3}
	fmt.Println(p1)
	changeX(p1)
	fmt.Println(p1)

	//
	p2 := Point{x: 2, y: 3}
	c2 := Circle{1.45, p2}
	fmt.Println(c2)

	//
	p3 := Point{x: 2, y: 3}
	c3 := Circle{1.45, p3}
	c3.setX(11)
	fmt.Println(c3)
}
