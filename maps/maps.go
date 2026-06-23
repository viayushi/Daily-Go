package main

import (
	"fmt"
	"maps"
)

func main() {

	m := make(map[string]int) // make(map[key]value)
	m["one"] = 1
	m["two"] = 2
	m["three"] = 3

	fmt.Println(m["one"])  // 1
	fmt.Println(m["four"]) // if key does not exist in map then it returns 0 value

	// map length
	fmt.Println(len(m)) // 3

	delete(m, "two") // delete key from map
	fmt.Println(m)   // map[one:1 three:3]

	// empty map
	// clear(m)

	// check if key exists
	value, ok := m["one"]
	if ok {
		fmt.Println(value)
	} else {
		fmt.Println("key does not exist")
	}

	map1 := map[string]int{"price": 40, "age": 90}
	fmt.Println(map1)

	// maps package
	fmt.Println(maps.Equal(m, map1))

}
