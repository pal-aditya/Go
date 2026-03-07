// package main

// import "fmt"

// var srray = [5]int{0, 1, 2, 3, 4} //Define and assign value

// func main() {
// 	s := [2]int{} //declare array
// 	s[0] = 12     // assigning values
// 	s[1] = 13
// 	srray[2] = 3 //Changing the values
// 	fmt.Println(srray)

// 	arr := [...]int{12, 13, 14, 15, 18} //not defining the Size //Go will dynamically set the value of size
// 	fmt.Println(arr)

// 	// Multidimensional array
// 	mda := [...][2]int{{}, {}}
// 	mda[1][1] = 3
// 	mda[1][0] = 9
// 	mda[0][0] = 6
// 	mda[0][1] = 8
// 	fmt.Println(mda)
// }

// Bubble sort

// package main

// import "fmt"

// var sl = []int{}

// func main() {
// 	n := append(sl, 19, 13, 18, 22, 27, 24)
// 	// fmt.Println(len(n))
// 	for i := 1; i < len(n); i++ {
// 		if n[i-1] > n[i] {
// 			temp := n[i-1]
// 			n[i-1] = n[i]
// 			n[i] = temp
// 		}
// 	}
// 	fmt.Println(n)
// }

// package main

// import "fmt"

// func main() {
// 	n := []int{12, 18, 19}
// 	mke := make([]int, 2)
// 	mke[0] = 18
// 	fmt.Println(n, mke)

// }

// package main

// import "fmt"

// var ug uint

// // var fl float64

// func main() {
// 	var b = 0b100101110
// 	var x = 0xf9e8010
// 	var o = 0o075765
// 	var ao = 0175476
// 	var wu = 234_54
// 	var ug = 5564
// 	var fl = "sdhjgjhsd"
// 	fl, f := "13", 0o075765
// 	jx := byte(255) // Legal but less idiomatic
// 	fmt.Println(b)
// 	fmt.Println(x)
// 	fmt.Println(o)
// 	fmt.Println(ao)
// 	fmt.Println(wu)
// 	fmt.Println(ug)
// 	fmt.Printf("%T\n", jx)
// 	// fmt.Println(fl[6])
// 	fmt.Println(fl, f, jx)

// }

package main

import "fmt"

// var j string

func main() {
	// var z []int
	// var y = [...]int{12, 14}
	// y[0] = 17
	// // y[4]=19
	// var x = [12]int{2: 5, 5: 4, 11: 1}
	// fmt.Println(x)
	// fmt.Println(z)
	// var sl = []int{14}
	// var c int
	// sl[0] = 18
	// sl = make([]int, 0, 19)
	// sl = append(sl, 12, 14)
	// for i := 1; i <= 18; i++ {
	// 	sl = append(sl, i)
	// }
	// c = cap(sl)
	// // var jl = []int{}
	// // l = sl[len(sl)-1]
	// fmt.Println(sl, c, len(sl))
	// x := make([]int, 0, 6)
	// i := 1
	// for i <= 6 {
	// 	x = append(x, i)
	// 	i += 1
	// }
	// y := x[:3:3]
	// y = append(y, 24)
	// y[1] = 88
	// fmt.Println(x, y, cap(x), cap(y))
	// z := make([]int, 6, 7)
	// num := copy(z, x)
	// fmt.Println(num, z)
	// var cp []int
	var x = []int{1, 2, 3, 4, 5, 6}
	// z := make([]int, 6)
	copy(x[4:], x[:2])
	fmt.Println(x) //cp)

}
