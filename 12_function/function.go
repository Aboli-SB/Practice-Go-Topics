package main

import "fmt"

// func add(a, b int) int {
// 	return a + b
// }

// // this for multiple return type
// func getLanguages() (string, string, int) {
// 	return "golang", "javascript", 20
// }

// func processIt(fn func(a int) int) {
// 	fn(1)
// }

func processIt() func(a int) int {
	return func(a int) int {
		return 1
	}
}

func main() {
	// fn := func(a int) int {
	// 	return 2
	// }
	fn := processIt()
	fmt.Println(fn(6))
	// result := add(3, 4)
	// fmt.Println(result)
	// fmt.Println(getLanguages())
	// lang1, _, lang3 := getLanguages()
	// fmt.Println(lang1, lang3)
}
