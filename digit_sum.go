//go:build ignore

package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("\n-- Welcome to Digit summing program --")
	number, sum := 0, 0
	fmt.Print("\nEnter the number : ")
	fmt.Scan(&number)
	string_number := ""
	if number <= 0 {
		fmt.Println("\nPlease enter a positive number...")
		return
	}
	for number > 0 {
		last_digit := number % 10
		sum += last_digit
		string_number += strconv.Itoa(last_digit)
		number /= 10
	}
	fmt.Print("\nSum of this number : ", sum)
	fmt.Println("\nNumber reversed : ", string_number)
}
