// package main

// import (
// 	"fmt"
// 	"os"
// )

// // import "fmt"

// // func main() {
// // 	j := add(4, 3)
// // 	fmt.Println(j)
// // }

// //	func add(x, y int) int {
// //		return x + y
// //	}
// // func add(val ...interface{}) ([]interface{}, error) {
// // 	out := make([]interface{}, 0, len(val))
// // 	for _, v := range val {
// // 		out = append(out, v)

// //		}
// //		return out, nil
// //	}
// func add(x ...interface{}) (interface{}, error) {
// 	// out := make([]interface{}, 0, 5)
// 	// for _, value := range x {
// 	// 	out = append(out, value)
// 	// }
// 	return x, nil
// }

// func main() {
// 	// var val []interface{}
// 	// err
// 	val, err := add(2, 5, 7, "ss", 1)
// 	if err != nil {
// 		fmt.Println(err)
// 		os.Exit(1)
// 	} else {
// 		fmt.Println(val)
// 	}
// 	// sl := make([]interface{}, 0, 5)
// 	// sl = append(sl, 2, 5, 8, 7, "fello", "world")
// 	// fmt.Println(sl)

// 	// mp := make(map[int]interface{})
// 	// mp[0] = "hello"
// 	// mp[3] = 25
// 	// fmt.Println(mp)
// 	// for key, value := range mp {
// 	// 	fmt.Println(key, value)
// }

// // var h = []int{}
// // h, g := add(2, 3, 4, 5, 6, 7, "hgf", true)
// // if g != nil {
// // 	fmt.Println(g)
// // 	os.Exit(1)
// // }
// // fmt.Println(h)
// // }
package main

// type limp func(int, int) int

// func add(x, y int) int { return x + y }
// func mul(x, y int) int { return x * y }

// // svar addss limp
// var sl []limp

// func main() {
// 	sl = append(sl, mul)
// 	sl = append(sl, add)
// 	fmt.Println(sl[1](2, 3))
// }
