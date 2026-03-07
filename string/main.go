// package main

// import "fmt"

// func main() {
// 	var s string
// 	fmt.Scanln(&s)
// 	j := ""
// 	for i := len(s) - 1; i >= 0; i-- {
// 		j += string(s[i])
// 	}
// 	fmt.Println(j)
// }

package main

import "fmt"

func main() {
	// j := map[int][]string{1: {"Alpha"}, 2: {"vales", "demo"}}
	// fmt.Println(j[2])
	// k := make(map[string]int, 10)
	// k["a"] = 11
	// fmt.Println(k["a"])
	// k := map[int]int{}
	// var i int = 0
	// for i <= 4 {
	// 	k[i] = (i + 2)
	// 	i += 1
	// }
	// fmt.Println(k[2])
	// var v string
	// var ok bool
	j := map[int]string{1: "hellow", 2: "world"}
	for k, v := range j {
		fmt.Println(k, v)
	}
	// m := make(map[int]string, 2)
	// m[1]
	// delete(j, 2)
	// v, ok = j[2]
	// fmt.Println()
	// fmt.Println(v, ok)
	// k[0] = "a"
	// k[]
}
