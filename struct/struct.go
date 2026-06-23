package main

import (
	"fmt"
	"time"
)

type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time
	customer  // struct k andar agar dusra struct refence karna hia tho ke skte hai
}

func newOrder(id string, amount float32, status string) *order { // pointer hai order struct ka
	myOrder3 := order{
		id:     id,
		amount: amount,
		status: status,
	}
	return &myOrder3 //ponter get karne k liye
}

// reciver type
func (o *order) changeStatus(status string) { //struct ka pehla letter
	// struct and function attached
	o.status = status // if i want to change the value of struct instance ki value chnage karne k liye pointer use karo warna wo copy use karega
} // dereference struct automatically karta hia

func (o order) getAmt() float32 {
	return o.amount
} // here we dont need pointers as we are not changing anything

type customer struct {
	name  string
	phone string
} // struct embedding

func main() {

	myOrder := order{
		id:     "1",
		amount: 48941.00,
		status: "deliverd",
	}

	myOrder.changeStatus("BLA BLA")

	myOrder.createdAt = time.Now()

	myOrder.customer.name = "kela"

	myOrder2 := order{
		id:        "2",
		amount:    47565,
		status:    "retuned",
		createdAt: time.Now(),
	}
	//Inline Structs
	language := struct {
		name   string
		isGood bool
	}{"Rahul", true}

	fmt.Println(language)
	fmt.Println(myOrder2.getAmt())
	fmt.Println(myOrder.amount)
	fmt.Println(myOrder)
	fmt.Println(myOrder2)
	myOrder3 := newOrder("8", 67.5, "partially paid")
	fmt.Println(myOrder3) // using constructors
	fmt.Println(myOrder3.status)

} // used mostly in object oriented programming classes ko behaviour attach karte hai vese hi struct mai bhi karte hai
// if something is not set in struct it takes zero vlaues

// constructors capitial first Letter in New
