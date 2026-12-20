//go:build ignore

package main

import (
	"fmt"
)

func main() {
	fmt.Println("\n-- Welcome to pyramid printer --")
	pyramid_row_count, star_count := 0, 1
	fmt.Print("\nEnter how many rows do you want in the pyramid : ")
	fmt.Scan(&pyramid_row_count)
	for j := pyramid_row_count; j > 0; j-- {
		for x := j; x > 0; x-- {
			fmt.Print(" ")
		}
		star_count++
		for i := 1; i < star_count; i++ {
			fmt.Print("* ")
		}
		fmt.Println()
	}
}
