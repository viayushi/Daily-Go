package main

import "fmt"

// enumerated types
type Mytype string // custom types

type OrderStatus int

const (
	Recived OrderStatus = iota
	Confirmed
	Prepared
	Delivered
)

func changeOrderStatus(status OrderStatus) {

}
func main() {
	fmt.Println("Printing", Delivered)
}
