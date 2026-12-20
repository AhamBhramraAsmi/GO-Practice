//go:build ignore

package main

import "fmt"

func main() {

	//Pass by value
	name := "not changed"
	changeByValue(name)
	fmt.Println(name)

	//Pass by pointer
	changeByPointer(&name)
	fmt.Println(name)

	//swap by pointer
	name1, name2 := "Name 1", "Name 2"
	fmt.Printf("\n\nName1 : %s Name2 : %s", name1, name2)
	swapByPointer(&name1, &name2)
	fmt.Printf("\n\nName1 : %s Name2 : %s", name1, name2)

	// changeByValue received a copy of name, so changes inside the function did not affect the original.
	// changeByPointer received the address of name, so *name changed the original variable.

}

func changeByValue(name string) {
	name = "changed through value"
}
func changeByPointer(name *string) {
	*name = "changed through pointer"
}
func swapByPointer(name1, name2 *string) {
	*name1, *name2 = *name2, *name1
}
