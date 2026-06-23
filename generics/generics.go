//Think of Generics as "Templates" or "Type-Safe placeholders."

/*
 * ARCHITECTURE NOTE: GENERICS (GO 1.18+)
 * 1. THE PROBLEM: Avoiding code duplication for different types
 * without sacrificing Type Safety.
 * 2. THE SOLUTION: Define functions/structs with type parameters [T any].
 * 3. CONSTRAINTS: You can restrict 'T' using interfaces (e.g., Number
 * interface with 'int | float64'). This keeps your code flexible
 * but prevents invalid types from being passed.
 * 4. WHY USE IT:
 * - Reusability: Write logic once for many types.
 * - Performance: The compiler generates optimized code for each type used.
 * - Safety: Unlike 'interface{}', the compiler knows exactly what type 'T' is.
 */

// T is a placeholder for the type (e.g., int, float64, string)
// any is a constraint (in this case, it means "any type")

// func PrintAnything[T any](input T) {
// 	fmt.Println(input)
// }

// Define a constraint that allows both integers and floats
package main

import "fmt"

type Number interface {
	int | float64
}

// Sum accepts any slice containing elements of type T (where T is a Number)
func Sum[T Number](numbers []T) T {
	var total T
	for _, v := range numbers {
		total += v
	}
	return total
}

func main() {
	fmt.Println(Sum([]int{1, 2, 3}))      // Works for ints
	fmt.Println(Sum([]float64{1.1, 2.2})) // Works for floats
}

// T is a placeholder. 'any' means it can be anything.
// type Box[T any] struct {
// 	Content T
// }

// // struct generics
// func main() {
// 	// A box for Integers
// 	intBox := Box[int]{Content: 10}

// 	// A box for Strings
// 	strBox := Box[string]{Content: "Hello Generics"}

// 	fmt.Println(intBox.Content) // Compiler knows this is an int
// 	fmt.Println(strBox.Content) // Compiler knows this is a string
// }

/*
 * ARCHITECTURE NOTE: GENERIC STRUCTS
 * 1. THE "T" PARAMETER: The [T any] makes the struct a "template."
 * 2. COMPILE-TIME CHECKING: Unlike 'interface{}', generic structs
 * guarantee type safety. The compiler validates the data type
 * when you initialize the struct.
 * 3. WHEN TO USE:
 * - Data Collections (Stacks, Queues, Linked Lists).
 * - Caches or Response Wrappers (e.g., Response[T] for API results).
 * - Any struct where the internal data type is a "variable" that
 * doesn't change the logic of the struct itself.
 */
