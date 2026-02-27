package main

import "fmt"

func main() {
	age := 10

	// if age >= 18 {
	// 	fmt.Println("person is an adult")
	// } else {
	// 	fmt.Println("person is not an adult")
	// }

	if age >= 18 {
		fmt.Println("person is adult")
	} else if age >= 12 {
		fmt.Println("person is teenager")
	} else {
		fmt.Println("person is a kiddo")
	}

	var role = "admin"
	var haspermission = false

	if role == "admin" && haspermission {
		fmt.Println("Admin has permission for this page!")
	}

	//can initialize variable in if also
	if class := 10; class >= 10 {
		fmt.Println("")
	}

	//go does not have ternary operator till now
}
