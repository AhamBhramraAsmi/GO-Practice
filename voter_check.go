//go:build ignore

package main

import (
	"fmt"
	"time"
)

func main() {
	for {
		fmt.Println("\n-- Welcome to Voter Check --")
		var marks, age int = 0, 0
		fmt.Print("\nEnter your age then marks in this line seperated by space :")
		fmt.Scan(&age, &marks)
		if age >= 0 && marks >= 0 {
			if age >= 18 && marks > 50 {
				time.Sleep(700 * time.Millisecond)
				fmt.Println("\nYou're eligible for voting!")
			} else {
				time.Sleep(700 * time.Millisecond)
				fmt.Println("\nYou're not eligible for voting...")
				if age < 18 {
					fmt.Println("\nAge is less than 18...")
				}
				if marks <= 50 {
					fmt.Println("\nMarks are not greater than 50...")
				}
			}
		} else {
			fmt.Println("\nPlease enter valid values...")
		}
		fmt.Print("\nDo you wish to continue? Y/N : ")
		yes_no := ""
		fmt.Scan(&yes_no)
		if yes_no == "n" || yes_no == "N" {
			fmt.Println("\n-- Thank you for using ! --\n")
			break
		}
	}
}
