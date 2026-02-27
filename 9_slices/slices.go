package main

import (
	"fmt"
	"slices"
)

// slice -> dynamic array
// most used construct in go
// + useful methods
func main() {
	// uninitialized slice is nil
	// var nums []int
	// fmt.Println(nums == nil)
	// fmt.Println(len(nums))

	// var number = make([]int, 4)
	// fmt.Println(number)

	// //Capacity -> maximum number of elements can fit
	// fmt.Println(cap(number))
	// fmt.Println(len(number))
	// number = append(number, 1)
	// fmt.Println(number)

	// num := []int{}
	// num = append(num, 1)
	// fmt.Println(num)
	// fmt.Println(cap(num))
	// fmt.Println(len(num))

	// var num = make([]int, 0, 4)
	// num = append(num, 7)
	// fmt.Println(num)
	// fmt.Println(cap(num))
	// fmt.Println(len(num))

	// var num2 = make([]int, len(num))

	// //copy function - used for slice

	// fmt.Println(num, num2)
	// copy(num2, num)
	// fmt.Println(num2)

	//slice operator
	// var nums = []int{1, 2, 3}
	// fmt.Println(nums[0:2])
	// fmt.Println(nums[:2])

	//equal
	var num1 = []int{1, 2}
	var num2 = []int{2, 1}

	fmt.Println(slices.Equal(num1, num2))
}
