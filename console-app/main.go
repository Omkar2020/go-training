package main

import (
	"fmt"
	"log"
	"strconv"

	"github.com/eiannone/keyboard"
)

func main() {

	err := keyboard.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = keyboard.Close()
	}()

	coffees := make(map[int]string)
	coffees[1] = "Cappucino"
	coffees[2] = "Latte"
	coffees[3] = "Americano"
	coffees[4] = "Mocha"
	coffees[5] = "Macchiato"
	coffees[6] = "Espresso"

	fmt.Println("MENU")
	fmt.Println("--------")
	fmt.Println("1--Cappucino")
	fmt.Println("2--Latte")
	fmt.Println("3--Americano")
	fmt.Println("4--Mocha")
	fmt.Println("5--Macchiato")
	fmt.Println("6--Espresso")
	fmt.Println("7--Quit")

	fmt.Println("Press Any Key on the Keyboard .Press Esc Key to quit")

	for {
		char, _, err := keyboard.GetSingleKey()
		if err != nil {
			log.Fatal(err)
		}

		//fmt.Println("You Pressed", char)
		if char == 'q' || char == 'Q' {
			break
		}

		i, _ := strconv.Atoi(string(char))
		//t := fmt.Sprintf("You Pressed %s", coffees[i])
		//fmt.Println(t)
		//clubbed both of the Lines
		fmt.Println(fmt.Sprintf("You Pressed %s", coffees[i]))

		// if key != 0 {
		// 	fmt.Println("You Pressed", char, key)
		// } else {
		// 	fmt.Println("You Pressed", char)
		// }

		// if key == keyboard.KeyEsc {
		// 	break
		// }

	}
	fmt.Println("Program Exiting ...")
	// reader := bufio.NewReader(os.Stdin)

	// for {
	// 	fmt.Print("->")

	// 	userInput, _ := reader.ReadString('\n')

	// 	//userInput = strings.Replace(userInput, "\n", "", -1)
	// 	userInput = strings.TrimSpace(userInput)
	// 	if userInput == "quit" {
	// 		break
	// 	} else {
	// 		fmt.Println(userInput)
	// 	}
	// }

}
