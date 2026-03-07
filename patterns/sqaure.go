package main

import (
	"fmt"
	"strings"
)

var n int
var countss int = 1

func main() {
	fmt.Println("Enter the number")
	fmt.Scanln(&n)
	if n <= 0 {
		fmt.Println("Error")
	} else {
		for i := 1; i <= n; i++ {
			for j := 1; j < 2; j++ {
				if i == n || i == 1 {
					fmt.Println(strings.Repeat("*", n))
				} else {
					fmt.Println("*" + strings.Repeat(" ", n-2) + "*")
				}
				// countss += 1
			}
			// fmt.Println(countss)
		}
	}
}
