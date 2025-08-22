package main

import (
	"fmt"
	"myapp/packageone"
)

var one = "One"

func main() {
	var somethingElse = "this is a block Level Variable"
	var one = "One"

	fmt.Println(one)
	fmt.Println("From Package One: " + somethingElse)
	myOne()

	newString := packageone.PublicVar
	fmt.Println(newString)
}

func myOne() {
	var one = "the number is One"
	fmt.Println(one)
}
