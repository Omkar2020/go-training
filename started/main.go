package main

//Variables discussion
import (
	"fmt"
)

func main() {
	fmt.Println("Hello, Bonjour Golang !")
	fmt.Println(helloGo("Bonjour -- means Good Morning in French"))
	var saySomething string
	saySomething = "Hello, this is a variable in Go"
	sayHello(saySomething)

}

func helloGo(whatToSay string) string {
	return fmt.Sprintf("Hello, %s my Gophers !", whatToSay)
}

func sayHello(saySomething string) {
	fmt.Println(saySomething)
}
