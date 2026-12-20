//go:build ignore

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("\n-- Welcome to Table & Sum calculator --")
	time.Sleep(600 * time.Millisecond)
	var sum, sum_var int
	x := 1
	fmt.Print("\nEnter a number for its table : ")
	fmt.Scan(&sum)
	for i := 1; i <= 10; i++ {
		fmt.Printf("\n%d x %d = %d", sum, i, sum*i)
		time.Sleep(700 * time.Millisecond)
	}
	for x <= 10 {
		sum_var += x
		x++
	}
	fmt.Printf("\n\nSum of numbers 1 to 10 : %d \n\n", sum_var)
}
