package main

import "fmt"

type status string

const (
	Pending  status = "pending"
	Starting status = "Starting"
	Running  status = "Running"
)

func statuss(x status) {
	fmt.Println("This is the", x)
}

func main() {
	statuss(Pending)
}
