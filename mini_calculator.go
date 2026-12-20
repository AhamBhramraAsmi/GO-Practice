//go:build ignore

package main

import (
	"fmt"
	"time"
)

func main() {
	for {
		fmt.Println("\n-- Welcome to Mini Calculator --\n")
		fmt.Print("Enter two numbers on a single line, separated by a space. For example: 1 2 : ")
		var num1, num2 int = 0, 0
		fmt.Scan(&num1, &num2)

		if num1 != 0 && num2 != 0 {
			if num1 < num2 {
				fmt.Println("\nThe subtraction result will be negative.")
				time.Sleep(800 * time.Millisecond)
			}
			fmt.Println("\nAddition :", num1+num2)
			time.Sleep(800 * time.Millisecond)
			fmt.Println("\nSubtraction :", num1-num2)
			time.Sleep(800 * time.Millisecond)
			fmt.Println("\nMultiplication :", num1*num2)
			time.Sleep(800 * time.Millisecond)
			if num1%num2 == 0 {
				fmt.Println("\nDivision :", num1/num2)
			} else {
				fmt.Printf("\nDivision : %.2f\n", float32(num1)/float32(num2))
			}
			time.Sleep(800 * time.Millisecond)
			fmt.Println("\nModulus :", num1%num2)
			time.Sleep(800 * time.Millisecond)
			fmt.Println("\n-- Thank you for using! --")
			fmt.Print("\nDo wish to continue ? Y/N : \n")
			yes_no := ""
			fmt.Scan(&yes_no)
			if yes_no == "n" || yes_no == "N" {
				break
			}
		} else {
			fmt.Println("\nPlease dont enter 0")
			fmt.Print("\nDo wish to continue ? Y/N : \n")
			yes_no := ""
			fmt.Scan(&yes_no)
			if yes_no == "n" || yes_no == "N" {
				break
			}
		}
	}
}
