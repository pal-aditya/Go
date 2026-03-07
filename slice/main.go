package main

import "fmt"

func main() {
	// Slices are dynamic arrays
	var a = []int{}
	fmt.Println(a)
	var s []string
	// We can also create slice with make([]<dataType>,<Length>,<Capacity>)
	// Length (len) = number of elements currently in the slice.
	// Capacity (cap) = number of elements the slice can hold before it must grow (reallocate memory).
	var j []string
	j = make([]string, 2, 5)
	j[0] = "ss"
	j[1] = "ff"
	fmt.Println(j)
	j = append(j, "ssdd") //for appending elements in slice
	fmt.Println(s)
	fmt.Println(j)

	// func copy(dst, src []Type) int
	// The copy built-in function copies elements from a source slice into a destination slice.
	//  (As a special case, it also will copy bytes from a string to a slice of bytes.)

}
