//go:build ignore

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("\n-- Welcome to Pattern printer --")
	time.Sleep(650 * time.Millisecond)
	star_rows := 0
	fmt.Print("\nEnter the number of rows you want in the pattern : ")
	fmt.Scan(&star_rows)
	time.Sleep(650 * time.Millisecond)
	for i := 1; i <= star_rows*2; i++ {
		fmt.Print("-")
	}
	time.Sleep(650 * time.Millisecond)
	fmt.Println("\n")
	for i := 1; i <= star_rows; i++ {
		for k := 1; k <= i; k++ {
			fmt.Print("* ")
			time.Sleep(450 * time.Millisecond)
		}
		time.Sleep(550 * time.Millisecond)
		fmt.Print("\n")
	}
	for i := 1; i <= star_rows*2; i++ {
		fmt.Print("-")
	}
	time.Sleep(650 * time.Millisecond)
	fmt.Println("\n\n-- Thank You for Using --\n")
}
