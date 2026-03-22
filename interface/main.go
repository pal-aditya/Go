package main

import "fmt"

type speak interface {
	speaking()
}

type person struct {
	name string
}

func (p person) speaking() {
	fmt.Println("Hi this is", p.name)
}

func talk(s speak) {
	s.speaking()
}

func main() {
	l := person{name: "Aditya"}
	talk(l)
}

// type shape interface {
// 	area() float32
// 	perimeter() float32
// }

// type circle struct {
// 	radius float32
// }

// type rectangle struct {
// 	length  float32
// 	breadth float32
// }

// func (c circle) area() float32 {
// 	return 2 * c.radius
// }

// func (c circle) perimeter() float32 {
// 	return 4 * c.radius
// }

// func (r rectangle) area() float32 {
// 	return r.length * r.breadth
// }

// func (r rectangle) perimeter() float32 {
// 	return 2 * (r.length + r.breadth)
// }

// func main() {

// }
