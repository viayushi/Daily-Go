package main

import (
	"fmt"
	"time"
)

//constants can be declared outside main
// also var can also be declared but shorthand
// cannot be used outside of functions

const pi = 3.14

func main() {
	const name = "golang"
	// name = "Go"
	// this will cause a compile-time error because constants cannot be reassigned

	fmt.Println(pi)
	fmt.Println(name)

	// constant grouping is also possible using parentheses
	const (
		port = 5000
		host = "localhost"
	)
	fmt.Println(port)
	fmt.Println(host)

	// for.go

	// no while loop in go but for can be used as while
	i := 1
	for i <= 5 {
		fmt.Println(i)
		i++
	}

	//infinite loop only use parantheses
	// for {
	// 	fmt.Println("This will run forever!")
	// }

	// classic for loop with initialization, condition, and post statement
	for j := 0; j < 5; j++ {
		fmt.Println(j)
	}

	// range keyword can be used to iterate over arrays, slices, maps, and strings
	for i := range 3 {
		fmt.Println(i)
	}

	// if else statement
	age := 20
	if age >= 18 {
		fmt.Println("You are an adult.")
	} else if age >= 12 {
		fmt.Println("You are a teenager.")
	} else {
		fmt.Println("You are a child.")
	}

	//double eqal required for comparison
	if age == 20 {
		fmt.Println("You are 20 years old.")
	}

	if age := 18; age <= 25 {
		fmt.Println("You are a young adult.")
	} // age variable is scoped to this if statement
	// age variable declared in the if statement is not accessible outside of it

	// go does not have a switch statement like other languages but it has a switch statement with some differences
	// switch statement can be used to replace multiple if else statements
	// switch statement can also be used with expressions
	// switch statement can also be used with fallthrough keyword to execute the next case even if the current case is true
	switch i {
	case 1:
		fmt.Println("One")
	case 2:
		fmt.Println("Two")
	case 3:
		fmt.Println("Three")
	default:
		fmt.Println("Other")
	}

	// multiple condition switch using time

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend!")
	default:
		fmt.Println("It's a weekday.")
	}

	// type switch can be used to determine the type of a variable
	whoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Println("I am an integer.")
		case string:
			fmt.Println("I am a string.")
		default:
			fmt.Printf("I am of type %T.\n", t) //%T is used to print the type of the variable
		}
	}
	whoAmI(42)
	whoAmI("Hello")
	whoAmI(3.14)
}

// here interface{} is the empty interface which can hold any type of value and type switch is used to determine the type of the value stored in the empty interface
// go does not have a ternary operator like other languages but it can be simulated using if else statements
