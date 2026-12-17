package main

import _ "fmt"


// Prototype interface
type Shape interface {
    print()
    clone() Shape
}

type Circle struct {
    color string
}

// Concrete prototype 
func (c *Circle) print() {
}

func (c *Circle) clone() Shape {
	return &Circle{}
}



func main() {

	greenCircle := &Circle{color: "Green"}
	blueCircle := &Circle{color: "Blue"}
	redCircle := &Circle{color: "Red"}


	greenClone := greenCircle.clone()
	blueClone := blueCircle.clone()
	redClone := redCircle.clone()


	greenCircle.print()
	blueCircle.print()
	redCircle.print()
	greenClone.print()
	blueClone.print()
	redClone.print()

}