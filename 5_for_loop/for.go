package main

import "fmt"

// for -> only construct in go for looping
func main() {
	//---> while loop
	// i := 1

	// for i <= 3 {
	// 	fmt.Println(i)
	// 	i = i + 1
	// }

	//---> infinite loop
	// for {
	// 	fmt.Println("1")
	// }

	//---> classic for loop
	// for i := 0; i <= 3; i++ {
	// 	// break ---> breaks the loop
	// 	//continue ---> breaks the current iteration
	// 	if i == 2 {
	// 		continue
	// 	}

	// 	fmt.Println(i)
	// }

	//go-version ---> 1.22 has new feature of range
	for i := range 10 {
		fmt.Println(i)
	}
}
