package main

import "fmt"

const pi = 3.14

type Shape interface {
	Area() float32
}
type Circle struct {
	radius float32
}
type Rectangle struct {
	length  float32
	breadth float32
}

func (c Circle) Area() float32 {
	return pi * c.radius * c.radius
}
func (r Rectangle) Area() float32 {
	return r.length * r.breadth
}
func CalculateArea(s Shape) float32 {
	return s.Area()
}
func main() {
	rect := Rectangle{length: 5, breadth: 3}
	circle := Circle{radius: 2.8}

	fmt.Println("Area of Rectangle is", CalculateArea(rect))
	fmt.Println("Area of Circle is", CalculateArea(circle))
}

//Contract" (the interface) and the "Implementer" (the struct)
/*
 * STUDY NOTE: INTERFACES VS STRUCTS
 * * 1. STRUCTS = "What it is" (Data)
 * - Holds state (fields/variables).
 * - Concrete: Tells the compiler exactly how much memory to allocate.
 * - Rigid: If a function asks for a Rectangle, you cannot give it a Circle.
 * * 2. INTERFACES = "What it does" (Behavior)
 * - A "Contract": A promise that a type has certain methods.
 * - Decoupling: The function (like CalculateArea) doesn't need to know
 * the details of the struct, only that it can fulfill the contract.
 * - Polymorphism: Allows you to treat different types (Circle, Rectangle,
 * Triangle) as the same type (Shape).
 * * 3. THE RULE OF THUMB:
 * - Accept Interfaces as parameters (flexible).
 * - Return Structs from functions (explicit).
 */
// no inheritance, no super no child no parent in go

// inteface gives polymorphism
