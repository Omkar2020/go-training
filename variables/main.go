package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"time"
)

const prompt = "and don't Type your Number in just and Press ENTER when Ready ."

func main() {
	//  //one-way declare ,then assign Two Steps
	//  var firstaNum int
	//  firstaNum = 10

	//  //another way,declare type,name and assign value in one line
	//  var secondNum  = 20

	// //one step variable : Declare Name,assign values and let go figure out the Type
	// substraction := 7

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	firstNum := r.Intn(8) + 2
	secondNum := r.Intn(8) + 2
	subtraction := r.Intn(8) + 2
	var answer = firstNum*secondNum - subtraction

	playTheGame(firstNum, secondNum, subtraction, answer)

}

func playTheGame(firstNum, secondNum, subtraction, answer int) {
	reader := bufio.NewReader(os.Stdin)
	//display a Welcome/Instruction
	fmt.Println("Guess the number")
	fmt.Println("=================")
	fmt.Println("")

	fmt.Println("Think the Number between 1 to 10 and ", prompt)
	reader.ReadString('\n')

	//take them through the Games Process
	fmt.Println("Multiply Your Number By ", firstNum, prompt)
	reader.ReadString('\n')

	fmt.Println("Now Multiply Your Number By ", secondNum, prompt)
	reader.ReadString('\n')

	fmt.Println("Divide the Result by  the Number you originally thought of ", prompt)
	reader.ReadString('\n')

	// fmt.Println("Now Subtract ", substraction, prompt)
	// reader.ReadString('\n')

	fmt.Println("Now Subtract ", subtraction, " from the Result", prompt)
	reader.ReadString('\n')

	//give them the Answer
	answer = firstNum*secondNum - subtraction
	fmt.Println("The Answer is ", answer, " !")

}
