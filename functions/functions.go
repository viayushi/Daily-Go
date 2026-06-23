package main

import "fmt"

func add(a int, b int) int { // (parameters) return type
	return a + b
}

func getLang() (string, string, bool) {
	return "java", "C++", false
}

func main() {
	result := add(2, 3)
	fmt.Println(result)
	fmt.Println(getLang())
	l1, l2, l3 := getLang()
	fmt.Println(l1, l2, l3)

}

//Functions in Go are first-class citizens: they can
// be assigned to variables, passed as arguments,
// and returned from other functions.

// if we want to vlaue but dont want to use it replace it with _ (underscore)

// in go we can return multiple values

// varibale ko function assign kr dkte ho function ko dusre funck k andr pass kr skte hai dusre mai fun return kr skte hai
// Function ko variable me store kar sakte ho
// add := func(a, b int) int {
//     return a + b
// }

// fmt.Println(add(2, 3))
