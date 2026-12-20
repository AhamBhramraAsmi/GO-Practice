//go:build ignore

package main

import "fmt"

func division(num1, num2 float64) float64 {
	result := num1 / num2
	return result
}
func validation() string {
	yn := " "
	for {
		fmt.Print("\nAnother one ? Y/N : ")
		fmt.Scan(&yn)
		if yn == "n" || yn == "N" {
			return "end"
		} else if yn == "y" || yn == "Y" {
			return "keep going"
		} else if yn != "n" && yn != "N" && yn != "Y" && yn != "y" {
			fmt.Println("\nPlease enter y or n only...")
		}
	}
}
func main() {
	fmt.Println("\n-- Welcome to safe divider --")
	num1, num2 := 0.0, 0.0
	for {
		fmt.Print("\nEnter two numbers : ")
		fmt.Scan(&num1, &num2)
		if num2 == 0 {
			fmt.Println("\ncannot divide by zero...")
			continue
		}
		result := division(num1, num2)
		fmt.Println("\nResult : ", result)
		answer := validation()
		if answer == "end" {
			break
		} else if answer == "keep going" {
			continue
		}
	}
}
