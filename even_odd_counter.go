//go:build ignore

package main

import (
	"fmt"
)

func main() {
	fmt.Println("\n-- Welcome to Even Odd Counter --")
	var num, even_count, odd_count int
	var even_arr, odd_arr []int
	fmt.Print("\nEnter a number 'n' : ")
	fmt.Scan(&num)

	for i := 1; i <= num; i++ {
		if i%2 == 0 {
			even_count++
			even_arr = append(even_arr, i)
		} else {
			odd_count++
			odd_arr = append(odd_arr, i)
		}
	}

	fmt.Printf("\nEven Numbers present from 1 to %d : %v \n amount : %d", num, even_arr, even_count)
	fmt.Printf("\nOdd Numbers present from 1 to %d : %v \n amount : %d \n", num, odd_arr, odd_count)
	fmt.Println("\nThank You for using ! \n")
}
