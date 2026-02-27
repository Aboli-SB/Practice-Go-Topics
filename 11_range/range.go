package main

import "fmt"

// iterating over data structure
func main() {
	// nums := []int{6, 7, 8}

	// for i := 0; i < len(nums); i++ {
	// 	fmt.Println(nums[i])
	// }

	// for i, num := range nums {
	// 	fmt.Println(num, i)
	// }

	// m := map[string]string{"fname": "Aboli", "lname": "More"}

	// for k, v := range m {
	// 	fmt.Println(k, v)
	// }

	//unicode code point rune
	//starting byte of rune
	//255 up till -> 1 byte
	for i, c := range "golang" {
		fmt.Println(i, c)
	}

	for i, c := range "golang" {
		fmt.Println(i, string(c))
	}
}
