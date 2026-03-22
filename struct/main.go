package main

import "fmt"

// func main() {
// 	type alpha struct {
// 		name string
// 		age  int
// 		rs   int
// 	}

// 	var jn = alpha{
// 		"ssss",
// 		12,
// 		23}

// 	demo := alpha{
// 		"dork",
// 		30,
// 		45}
// 	var jk []alpha
// 	jk = []alpha{
// 		{name: "Aadu", age: 55, rs: 87},
// 		{name: "alpha", age: 77, rs: 47},
// 	}
// 	for i, v := range jk {
// 		fmt.Println(i, v.name, v.age)
// 	}
// 	fmt.Println(jn.age, demo.age)
// 	fmt.Println(jn.name, demo.name)

// 	mp := map[int]alpha{1: {name: "dk", age: 8, rs: 9}, 2: {name: "a", age: 7, rs: 9}}
// 	fmt.Println(mp[1].age)
// }

// func add(x *int) int {
// 	*x = *x + 3
// 	return *x
// }
// type order struct {
// 	id            int
// 	paymentMethod string
// 	status        string
// }

// func (o *order) setID(id int) {
// 	o.id = id
// }

// func (o *order) setpaymentmethod(payment string) {
// 	o.paymentMethod = payment
// }

// func (o *order) setstatus(sts string) {
// 	o.status = sts
// }
// func newOrder(id int, paymentmethod string, status string) *order {
// 	return &order{
// 		id:            id,
// 		paymentMethod: paymentmethod,
// 		status:        status,
// 	}
// }

type address struct {
	country  string
	state    string
	district string
}

type person struct {
	name    string
	contact int
	address
}

func Newinitval(cnt string, stte string, dstrct string, name string, cntct int) *person {
	return &person{
		address: address{
			country:  cnt,
			state:    stte,
			district: dstrct,
		},
		name:    name,
		contact: cntct,
	}
}

func (m *person) updateMobile(x int) {
	m.contact = x
}

func main() {
	// var aditya person
	aditya := Newinitval("India", "Haryana", "FBD", "Aditya", 7982813726)
	fmt.Println(aditya.name)
	aditya.updateMobile(9811645465)
	fmt.Println(aditya.contact)

	// var myOrder order
	// // myOrder.id = 351
	// // myOrder.paymentMethod = "cc"
	// // myOrder.status = "Completed"

	// myOrder.setID(354)
	// myOrder.setstatus("Done")
	// myOrder.setpaymentmethod("cc")
	// // fmt.Println(myOrder.id)
	// fmt.Println(myOrder.id)
	// fmt.Println(myOrder.paymentMethod)
	// fmt.Println(myOrder.status)

	// j := newOrder(257, "dc", "complt")
	// fmt.Println(j)
	// 	x := 4
	// 	fmt.Println(add(&x))
	// 	fmt.Println(x)
	// type animal struct {
	// 	name   string
	// 	typeof string
	// }

	// var cow animal
	// cow.name = "dolly"
	// cow.typeof = "Domestic"
	// fmt.Println(cow.name, cow.typeof)

	// // Slice type
	// var sl []animal
	// sl = append(sl, animal{name: "gg", typeof: "5"})

	// // Map type
	// mp := map[int]animal{1: {name: "sdsd", typeof: "554"}, 2: {name: "dsas", typeof: "8888"}}
	// var x int
	// fmt.Println(mp[2].name)
	// x := 10
	// fmt.Println(x == 10)
	// true := 5
	// fmt.Println(true)

}
