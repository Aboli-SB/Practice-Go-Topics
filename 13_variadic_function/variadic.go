package main

import "fmt"

// func sum(nums ...int) int {
// 	total := 0
// 	for _, num := range nums {
// 		total = total + num
// 	}
// 	return total
// }

// // for different type parameters
// func msg(value ...interface{}) string {
// 	fmt.Println(value...)
// 	return "msg function executed"
// }

func msg(values ...int) int {
	total := 0
	for _, value := range values {
		total = total + value
	}
	return total
}

func main() {
	// result := sum(3, 4, 5, 6)
	// nums := []int{3, 7, 2, 6}
	// result := sum(nums...)
	// fmt.Println(result)
	// result := msg("helllo", 8)
	// fmt.Println(result)

	fmt.Println(msg(6, 6, 6))
}
