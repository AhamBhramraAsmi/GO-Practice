//go:build ignore

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("\n-- Welcome to Grade Machine --")
	var day_number, marks int
	time.Sleep(600 * time.Millisecond)
	fmt.Print("\nEnter a number (1–7) to see the corresponding day of the week: ")
	fmt.Scan(&day_number)
	time.Sleep(600 * time.Millisecond)
	switch day_number {
	case 1:
		fmt.Println("\nIts Monday !")
	case 2:
		fmt.Println("\nIts Tuesday !")
	case 3:
		fmt.Println("\nIts Wednesday !")
	case 4:
		fmt.Println("\nIts Thursday !")
	case 5:
		fmt.Println("\nIts Friday !")
	case 6:
		fmt.Println("\nIts Saturday !")
	case 7:
		fmt.Println("\nIts Sunday !")
	default:
		fmt.Println("\nPlease enter a valid value...")
	}
	time.Sleep(650 * time.Millisecond)
	fmt.Print("\nEnter marks : ")
	fmt.Scan(&marks)
	switch {
	case marks >= 90:
		fmt.Println("\nGrade : A \n")
	case marks >= 80:
		fmt.Println("\nGrade : B \n")
	case marks >= 70:
		fmt.Println("\nGrade : C \n")
	default:
		fmt.Println("\nGrade : F")
	}
	fmt.Println("\n-- Thankyou for using --\n")
}
