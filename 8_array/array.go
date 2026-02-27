package main

import "fmt"

// numbered sequence of specfic length
func main() {
	//zeroed values if [3]int has only element it will have remaining zero
	//string -> "", bool -> false
	var nums [4]int

	nums[0] = 1
	fmt.Println(len(nums))
	fmt.Println(nums[0])
	fmt.Println(nums)

	//declaration and initialization at the same time
	number := [3]int{1, 2, 3}
	fmt.Println(number)

	//2d array
	no := [2][2]int{{3, 4}, {5, 6}}
	fmt.Println(no)
}
