package main

import "fmt"

func main() {
	//simple values

	fmt.Println(1)            // integer
	fmt.Println(3.14)         // floating-point number
	fmt.Println(true)         // boolean
	fmt.Println("Hello, Go!") // string
	// Go also has a zero value for each type,
	// which is the default value when a variable is declared without an explicit initialization.
	var zeroInt int
	var zeroFloat float64
	var zeroBool bool
	var zeroString string
	fmt.Println(zeroInt)    // 0
	fmt.Println(zeroFloat)  // 0.0
	fmt.Println(zeroBool)   // false
	fmt.Println(zeroString) // empty string
}
