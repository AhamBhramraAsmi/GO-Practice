//go:build ignore

package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

func main() {
	fmt.Println("\n-- Welcome to Rock Paper Siccors simulator --")
	time.Sleep(590 * time.Millisecond)

	fmt.Println("\n-- Rules --\n")
	time.Sleep(590 * time.Millisecond)

	fmt.Println("1. For Rock enter 1")
	time.Sleep(590 * time.Millisecond)

	fmt.Println("2. For Paper enter 2")
	time.Sleep(590 * time.Millisecond)

	fmt.Println("3. For Scissors enter 3")

	move, comp, comp_string, comp_win_count, user_win_count, round_counter := " ", 0, " ", 0, 0, 0
	for {
		time.Sleep(590 * time.Millisecond)
		fmt.Println("\n------------------------------")
		time.Sleep(590 * time.Millisecond)
		fmt.Print("\nWhat's your move ? 1/2/3 : ")
		fmt.Scan(&move)

		//computer's moves calculation

		time.Sleep(590 * time.Millisecond)
		if move == "1" || move == "2" || move == "3" {
			comp = rand.Intn(3) + 1
			switch comp {
			case 1:
				fmt.Println("\nComputer's move : Rock")
			case 2:
				fmt.Println("\nComputer's move : Paper")
			case 3:
				fmt.Println("\nComputer's move : Scissors")
			}
			round_counter++
		} else if move == "x" || move == "X" {
			break
		} else {
			fmt.Println("\nPlease enter valid value")
		}

		//winner calculation

		fmt.Println("\n------------------------------")
		time.Sleep(590 * time.Millisecond)
		comp_string = strconv.Itoa(comp)
		if comp_string == move {
			fmt.Println("\nIts a tie . . .")
		} else if comp_string == "1" && move == "2" {
			fmt.Println("\nYou win !")
			user_win_count++
		} else if comp_string == "2" && move == "1" {
			fmt.Println("\nComputer wins !")
			comp_win_count++
		} else if comp_string == "3" && move == "2" {
			fmt.Println("\nComputer wins !")
			comp_win_count++
		} else if comp_string == "2" && move == "3" {
			fmt.Println("\nYou win !")
			user_win_count++
		} else if comp_string == "3" && move == "1" {
			fmt.Println("\nYou win !")
			user_win_count++
		} else if comp_string == "1" && move == "3" {
			fmt.Println("\nComputer wins !")
			comp_win_count++
		}
	}

	//score printing

	if round_counter != 0 {
		fmt.Println("\n------------------------------")
		time.Sleep(590 * time.Millisecond)
		fmt.Print("\nCalculating Score")
		for i := 1; i <= 3; i++ {
			fmt.Print(".")
			time.Sleep(540 * time.Millisecond)
		}
		fmt.Println()

		time.Sleep(590 * time.Millisecond)
		fmt.Println("\nComputer's Score : ", comp_win_count)
		time.Sleep(590 * time.Millisecond)
		fmt.Println("\nYour Score : ", user_win_count)
		time.Sleep(590 * time.Millisecond)

	}

	//Thank you message

	fmt.Println("\n------------------------------")
	time.Sleep(590 * time.Millisecond)
	fmt.Println("\n-- Thank You for using ! --")
	time.Sleep(590 * time.Millisecond)
	fmt.Println("\n------------------------------\n")
}
