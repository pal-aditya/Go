package main

import (
	"fmt"
	"sync"
)

// func sliceprnt[T interface{}](x []T) interface{} {
// 	for _, val := range x {
// 		return val
// 	}
// 	return nil
// }

// func main() {
// 	num := []any{1, 2, 4, 9, 8, 7}
// 	fmt.Println(num)
// }
// type sliceprnt[T any] struct {
// 	element []interface{}
// }

func add(x, y int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println(x + y)

}

func main() {
	// nums := 15
	wg := sync.WaitGroup{}
	for i := 0; i < 15; i++ {
		wg.Add(1)
		go add(i, i+2, &wg)
		// fmt.Println(j)
	}
	wg.Wait()
	// time.Sleep(time.Second * 2)

	// nums := sliceprnt[string]{element: []interface{}{"golang", "go"}}
	// fmt.Println(nums.element...)
}
