// In go we use slices instead of arrays
// because they are more flexible and can
// grow and shrink in size just like vectors in C++
package main

import (
	"fmt"
	"slices"
)

func main() {
	// uninitalized slice is nil
	var nums []int // just dont mention the size
	nums = append(nums, 1)
	nums = append(nums, 2)
	nums = append(nums, 3)
	fmt.Println(len(nums))

	var nums1 = make([]int, 2, 4)
	// make is used to create slices, maps, and channels.
	// Here we are creating a slice of int with length 2
	// a third parameter can also be specified to specify the capacity of the slice
	// capacity -> numbers it can fit before it needs to be resized.

	// size defined from make will alwyas remain 0 and then the sppend will happen

	nums1 = append(nums1, 5)
	fmt.Println(nums1)
	fmt.Println(cap(nums1))
	fmt.Println(len(nums1))
	// here output = [0 0] just like array and not nil because we have specified the length of the slice

	// copy function is used to copy elements from one slice to another.
	var nums3 = make([]int, 0, 5)
	nums3 = append(nums3, 3)
	var nums4 = make([]int, len(nums3))

	copy(nums4, nums3) //destination, source
	fmt.Println(nums3, nums4)

	// slice operator

	var nums5 = nums3[0:1] // start index (inclusive), end index (exclusive)
	fmt.Println(nums5)

	var nums6 = nums3[:1] // start index is 0 by default
	fmt.Println(nums6)

	var nums7 = nums3[0:] // end index is len(slice) by default
	fmt.Println(nums7)
	// slices package provides functions to manipulate slices, such as copy and append.
	fmt.Println(slices.Equal(nums3, nums4)) // true

	// 2D slices
	var nums9 = [2][2]int{{1, 2}, {3, 4}}
	fmt.Println(nums9)
}
