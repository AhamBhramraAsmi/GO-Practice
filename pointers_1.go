//go:build ignore

package main

import "fmt"

func main() {
	// 1. Variable and its address
	age := 21
	fmt.Println("age       :", age)
	fmt.Println("&age      :", &age)

	// 2. Pointer creation
	p := &age
	fmt.Println("p         :", p)
	fmt.Println("*p        :", *p)
	fmt.Println("p == &age :", p == &age)

	// 3. changing value through pointer
	*p = 25
	fmt.Println("age after *p = 25 :", age)

	// 4. pointer's address
	fmt.Println("&p       :", &p)

	// 5. Pointer to pointer
	pp := &p
	fmt.Println("**pp     :", **pp)

	// 6. two variables, two different addresses
	a, b := 1, 2
	fmt.Println("&a, &b   :", &a, &b)

	// 7. two pointers, one variable
	q := p
	*q = 99
	fmt.Println("age after *q = 99 :", age)
	fmt.Println("p == q   :", p == q)
}
