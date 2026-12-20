//go:build ignore

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("\n-- Welcome to Mini ATM --")
	balance := 5000
	choice := 0
	for {
		time.Sleep(570 * time.Millisecond)
		fmt.Println("\n1. Check Balance\n2. Deposit\n3. Withdraw\n4. Exit")
		fmt.Print("\nEnter your choice : ")
		fmt.Scan(&choice)
		if choice == 1 {
			fmt.Println("\nBalance :", balance)
			time.Sleep(700 * time.Millisecond)
			fmt.Println("\n---------------")
			time.Sleep(500 * time.Millisecond)
		} else if choice == 2 {
			deposit := 0
			time.Sleep(700 * time.Millisecond)
			fmt.Printf("\nEnter the deposit amount : ")
			fmt.Scan(&deposit)
			if deposit <= 0 {
				fmt.Println("\nEnter a positive amount...")
				continue
			}
			balance += deposit
			time.Sleep(700 * time.Millisecond)
			fmt.Println("\nCurrent balance : ", balance)
			time.Sleep(700 * time.Millisecond)
			fmt.Println("\n---------------")
			time.Sleep(500 * time.Millisecond)
		} else if choice == 3 {
			withdraw := 0
			time.Sleep(700 * time.Millisecond)
			fmt.Printf("\nEnter withdrawl amount : ")
			fmt.Scan(&withdraw)
			if withdraw <= 0 {
				fmt.Println("\nEnter a positive amount...")
				continue
			}
			if withdraw > balance {
				time.Sleep(700 * time.Millisecond)
				fmt.Println("\nInsufficient balance...")
			} else {
				balance -= withdraw
				time.Sleep(700 * time.Millisecond)
				fmt.Println("\nAmount withdrawn :", withdraw)
				time.Sleep(500 * time.Millisecond)
				fmt.Println("\nBalance after withdrawl :", balance)
			}
			time.Sleep(700 * time.Millisecond)
			fmt.Println("\n---------------")
			time.Sleep(500 * time.Millisecond)
		} else if choice == 4 {
			fmt.Println("\n---------------")
			break
		} else {
			time.Sleep(700 * time.Millisecond)
			fmt.Println("\nPlease enter a valid value...")
			time.Sleep(700 * time.Millisecond)
			fmt.Println("\n---------------")
			time.Sleep(500 * time.Millisecond)
		}
	}
	time.Sleep(700 * time.Millisecond)
	fmt.Println("\n-- Thank You for using ! --\n")
}
