// used to iterate on data structures
package main

import "fmt"

func main() {

	nums := []int{6, 7, 8}
	for i := 0; i < len(nums); i++ {
		fmt.Println(nums[i])
	}

	sum := 0
	for i, num := range nums { // index, value
		sum = sum + num
		fmt.Println(num, i)
	}
	fmt.Println(sum)

	m := map[string]string{"fname": "jhon", "lname": "thomas"}
	for key, value := range m {
		fmt.Println(key, value)
	}

	// if i return here only key or only value it will dispaly only the keys
	for key := range m {
		fmt.Println(key)
	}

	// also used on strings
	// c is unicore values rune values
	// rune stores char
	// i is starting byte of rune
	// if thr char at first take more than 1 byte
	// then next i will not be 1 like in index

	for i, c := range "golang" {
		fmt.Println(i, c)
	}
}
