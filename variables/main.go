package main

import "fmt"

func main() {
	var name string = "golang"
	//var var_name typeOfVariable = value
	var name2 = "Go"
	// type is inferred from the value
	var age int = 10
	// many type of int availabe but go optimizes based on cpu architecture
	fmt.Println("Hello, " + name + "!")
	fmt.Println(age)
	fmt.Println("Hello, " + name2 + "!")

	//shorthand syntax for declaring and initializing a variable
	name3 := "Gopher"
	fmt.Println("Hello, " + name3 + "!")
}
