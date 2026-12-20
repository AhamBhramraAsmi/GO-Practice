//go:build ignore

package main

import "fmt"

func main() {
	var (
		name string = "Bhramra"
		age  int    = 21
	)
	CGPA := 8.0
	isStudent := true
	fmt.Printf("              --Intro Card--\n")
	fmt.Printf("\nName : %s", name)
	fmt.Printf("\t          Age : %d \n", age)
	fmt.Printf("\nCGPA : %.2f", CGPA)
	fmt.Printf("\t          Is this person a student : %t \n", isStudent)
	fmt.Printf("\n            --Thank you for using--")
}
