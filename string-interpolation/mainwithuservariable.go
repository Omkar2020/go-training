package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/eiannone/keyboard"
)

var reader *bufio.Reader

type User struct {
	UserName        string
	Age             int
	FavouriteNumber float64
	OwnPet          bool
}

func main() {
	reader = bufio.NewReader(os.Stdin)

	var user User
	user.UserName = readString("What is your Name : ")
	user.Age = readInt("What is your Age : ")
	user.FavouriteNumber = readFloat("What is your Favourite Number : ")
	user.OwnPet = readBool("Do you own a pet? (y/n): ")
	fmt.Printf("Hello....Your name is %s and you are %d years old.Your Favorite Number is %.2f.Own a Pet : %t\n",
		user.UserName,
		user.Age,
		user.FavouriteNumber,
		user.OwnPet)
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

func readInt(s string) int {
	for {
		fmt.Print(s)
		prompt()

		userInput, _ := reader.ReadString('\n')
		userInput = cleanInput(userInput)

		num, err := strconv.Atoi(userInput)
		if err != nil {
			fmt.Println("Invalid input. Please enter a valid integer.")
		} else {
			return num
		}
	}

}
func readFloat(s string) float64 {
	for {
		fmt.Print(s)
		prompt()

		userInput, _ := reader.ReadString('\n')
		userInput = cleanInput(userInput)

		num, err := strconv.ParseFloat(userInput, 64)
		if err != nil {
			fmt.Println("Invalid input. Please enter a valid float.")
		} else {
			return num
		}
	}

}

func readBool(s string) bool {
	err := keyboard.Open()
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		_ = keyboard.Close()
	}()

	for {
		fmt.Print(s)
		char, _, err := keyboard.GetSingleKey()
		if err != nil {
			log.Fatal(err)
		}
		if strings.ToLower(string(char)) != "y" && strings.ToLower(string(char)) != "n" {
			fmt.Println("Invalid input. Please enter 'y' for Yes or 'n' for No.")
		} else if char == 'n' || char == 'N' {
			return false
		} else if char == 'y' || char == 'Y' {
			return true
		}

	}
}
