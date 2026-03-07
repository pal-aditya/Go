package main

import "fmt"

var i int
var inp int

// Generate 2's table
func main() {
	// var i int = 1
	fmt.Println("Please enter the Integer")
	fmt.Scanln(&inp)
	fmt.Println("Table of", inp)
	// counts := 1
	for i = 1; i <= 10; i++ {
		value := inp * i
		fmt.Println(inp, "*", i, "=", value)
	}
}

// func main() {
// 	var age int
// 	fmt.Println("Can I Drive?\nEnter your Age")
// 	fmt.Scanln(&age)
// 	if age < 18 {
// 		wait := 18 - age
// 		fmt.Println("No you've to wait till", wait, "years")
// 	} else {
// 		fmt.Println("You should get an license")
// 	}
// }

// package main

// import "fmt"

// var a int
// var b int
// var a int
// var b int
// var c int

// func main() {
// 	fmt.Scanln(&c)
// 	addition(12, 14, c)
// }

// func addition(a int, b int, c int) {
// 	// c := a + b
// 	// fmt.Println(c)
// 	switch {
// 	case c == 1:
// 		d := a + b
// 		fmt.Println(d)
// 	case c == 2:
// 		fmt.Println(a * b)
// 	}
// }
