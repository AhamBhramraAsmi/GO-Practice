//go:build ignore

package main

import (
	"fmt"
	"strconv"
	"time"
)

func main() {
	fmt.Println("\n-- Welcome to Number Guessing Challenge --")
	time.Sleep(700 * time.Millisecond)
	fmt.Println("\nPress 'x' to leave the challenge, when asked for number...")
	time.Sleep(700 * time.Millisecond)
	var num_string string
	for {
		fmt.Print("\nEnter the number : ")
		fmt.Scan(&num_string)
		if num_string == "x" {
			break
		}
		value, err := strconv.Atoi(num_string)
		if err != nil {
			fmt.Println("\nPlease enter a valid value...")
			continue
		}
		if value > 7 {
			fmt.Println("\nEntered number is bigger")
		} else if value < 7 {
			fmt.Println("\nEntered number is smaller")
		} else if value == 7 {
			fmt.Println("\nBingo !")
			break
		}
		time.Sleep(600 * time.Millisecond)
	}
	fmt.Println("\n-- Thank you for using --\n")
}
