package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var reader *bufio.Reader

func main() {

	reader = bufio.NewReader(os.Stdin)
	userName := readString("What is your Name : ")
	userAge := readInt("What is your Age : ")
	fmt.Printf("Hello....Your name is %s and you are %d years old.\n", userName, userAge)

	//fmt.Println("Hello....Your name is", userName, "and you are", userAge, "years old.")

	// fmt.Println("Your age is ", userAge)

	//fmt.Println("Hello....Your name is ", userName, "and you are ", userAge, "years old.")

	// userInput := readString("What is your Input : ")

	// fmt.Println("Hello....Your name is  ", userInput)

}

func prompt() {
	fmt.Print("-> ")
}

func readString(s string) string {
	for {
		fmt.Print(s)
		prompt()

		userInput, _ := reader.ReadString('\n')
		userInput = cleanInput(userInput)
		// userInput = strings.Replace(userInput, "\r\n", "", -1)
		// userInput = strings.Replace(userInput, "\n", "", -1)

		if userInput == "" {
			fmt.Println("Input cannot be empty. Please try again.")
		} else {
			return userInput
		}
	}

}

func cleanInput(input string) string {
	input = strings.Replace(input, "\r\n", "", -1) // Windows line ending
	input = strings.Replace(input, "\n", "", -1)   // Unix line ending
	input = strings.Replace(input, "\r", "", -1)   // Old Mac line ending
	return strings.TrimSpace(input)                // Remove any remaining whitespace
}

// func readInt(s string) int {
// 	for {
// 		fmt.Print(s)
// 		prompt()

// 		userInput, _ := reader.ReadString('\n')
// 		userInput = strings.TrimSpace(userInput)
// 		userInput = strings.TrimSpace(userInput)

// 		num, err := strconv.Atoi(userInput)
// 		if err != nil {
// 			fmt.Println("Invalid input. Please enter a valid integer.")
// 		} else {
// 			return num
// 		}

// 	}

func readInt(s string) int {
	for {
		fmt.Print(s)
		prompt()

		userInput, _ := reader.ReadString('\n')
		userInput = cleanInput(userInput)
		// userInput = strings.Replace(userInput, "\r\n", "", -1)
		// userInput = strings.Replace(userInput, "\n", "", -1)

		// if userInput == "" {
		// 	fmt.Println("Input cannot be empty. Please try again.")
		// 	continue
		// }

		num, err := strconv.Atoi(userInput)
		if err != nil {
			fmt.Println("Invalid input. Please enter a valid integer.")
		} else {
			return num
		}
	}

}
