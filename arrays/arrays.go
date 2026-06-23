package main

import "fmt"

func main() {
	var nums [4]int
	// variable name  [size]type {array of size 4 of type int}
	nums[0] = 1
	fmt.Println(nums[0])
	// inside array default value of int is 0 so the rest of the elements will be 0
	fmt.Println(len(nums))

	// initialize while declaring
	nums2 := [4]int{1, 2, 3, 4}
	fmt.Println(nums2)

	// 2d array
	nums3 := [2][3]int{{7, 5, 9}, {1, 2, 3}}
	fmt.Println(nums3)

	// fixed size array memmory optimization constant time access but not flexible
}
