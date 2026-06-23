package main

import "fmt"

func sum(nums ...int) int {

	//func sum(nums ...interface{})  use interface {} when type not defined

	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func main() {
	nums := []int{5, 6, 7, 8}
	result := sum(nums...) //slice mai var right side dots
	fmt.Println(1, 2, 3, 4, 89, false)
	//result := sum(2, 3, 4, 5)
	fmt.Println(result)
}
