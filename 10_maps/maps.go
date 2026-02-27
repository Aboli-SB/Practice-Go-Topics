package main

import "fmt"

// maps -> hash, object, dict
func main() {
	//creating map
	m := make(map[string]string)

	//setting an element
	m["name"] = "golang"
	m["area"] = "backend"

	//get an element
	fmt.Println(m["name"], m["area"])
	//IMP.if key does not exists in the map then it returns zero value(nothing)
	fmt.Println(m["phone"])

	n := make(map[string]int)
	n["age"] = 20
	fmt.Println(n["age"], n["date"])

	//length function
	fmt.Println(len(m))

	//delete function to delete any entry
	delete(m, "area")

	fmt.Println(m)

	//To remove all elements and to empty the map
	clear(m)

	fmt.Println(m)

	o := map[string]int{"price": 20, "phones": 9}

	v, ok := o["price"]
	if ok {
		fmt.Println("all ok")
	} else {
		fmt.Println("not ok")
	}
	fmt.Println(ok)
	fmt.Println(v)
}
