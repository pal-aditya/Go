package main

import (
	"fmt"
	"sync"
)

// func emailsender(t chan string, done chan bool) {
// 	defer func() {
// 		done <- true
// 	}()
// 	for email := range t {
// 		fmt.Println("sending mail...", email)
// 	}
// 	// close(t)
// }

type post struct {
	views int
	wg    sync.Mutex
}

func (P *post) social(wg *sync.WaitGroup) {
	defer func() {
		wg.Done()
	}()
	P.wg.Lock()
	P.views += 1
	P.wg.Unlock()
}

func main() {
	var wg sync.WaitGroup
	j := post{views: 0}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go j.social(&wg)
	}
	wg.Wait()
	fmt.Println(j.views)
	// func sender(a chan<- int) {
	// 	for i := 0; i <= 4; i++ {
	// 		a <- i + 2
	// 	}
	// 	close(a)
	// }

	// email := make(chan string, 5)
	// done := make(chan bool)
	// go emailsender(email, done)
	// j := map[int]string{0: "alpha@h.com", 1: "b@j.com", 2: "c@k.com"}
	// for k := 0; k < len(j); k++ {
	// 	email <- j[k]
	// }
	// close(email)
	// <-done
	// var j chan<- int
	// j := make(chan int, 5)
	// fmt.Println(cap(j))
	// go sender(j)
	// for i := 0; i < 5; i++ {
	// 	fmt.Println(<-j)
	// }
	// fmt.Println(len(j))
	// defer close((j))
	// fmt.Println(<-j)
}
