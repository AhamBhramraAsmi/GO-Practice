//go:build ignore

package main

import "fmt"

func printLine() {
	fmt.Print("\n-----------\n")
}
func printTitle(title string) {
	printLine()
	fmt.Print(" ", title)
	printLine()
}
func greet(name string, times int) {
	for i := 1; i <= times; i++ {
		fmt.Println("\n", name)
	}
}
func main() {
	printLine() // first function called

	title, amount, name := "", 0, " "
	fmt.Print("\nEnter title for banner : ")
	fmt.Scan(&title)

	printTitle(title) // second function called

	fmt.Print("\nEnter the string you want to print : ")
	fmt.Scan(&name)
	fmt.Printf("\nEnter number of times to print '%s' : ", name)
	fmt.Scan(&amount)

	printLine()
	greet(name, amount)
	printLine()

	printTitle("Menu")
	greet("Hello", 2)
	printTitle("Thanks")
}
