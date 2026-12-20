//go:build ignore

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("\n-- Welcome to Mini Quiz --")
	time.Sleep(600 * time.Millisecond)
	score, yes_no, ans1, ans2, ans3 := 0, " ", " ", " ", " "
	fmt.Print("\nAre you ready to start ? y/n : ")
	fmt.Scan(&yes_no)

	if yes_no == "y" || yes_no == "Y" {
		time.Sleep(580 * time.Millisecond)
		fmt.Println("\nAlright!")
		time.Sleep(580 * time.Millisecond)
		fmt.Println("\nHere's your question : ")

		//ques 1

		time.Sleep(580 * time.Millisecond)
		fmt.Println("\nQ1 :\nx := 5\nx = x * -1\nfmt.Println(x)")
		time.Sleep(580 * time.Millisecond)
		fmt.Print("\nA) 5\nB) -5\nC) 0\nD) Error \nYour choice : ")
		fmt.Scan(&ans1)
		if ans1 == "B" || ans1 == "b" || ans1 == "-5" {
			time.Sleep(580 * time.Millisecond)
			fmt.Println("\nBravo! you got it right")
			score++
		} else {
			time.Sleep(580 * time.Millisecond)
			fmt.Println("\nWrong ! the answer is option B : -5")
		}

		//ques 2

		time.Sleep(580 * time.Millisecond)
		fmt.Println("\nQ2 :\nWhat is the value of 2^3 + 3^2 ?")
		time.Sleep(580 * time.Millisecond)
		fmt.Print("\nA) 13\nB) 15\nC) 17\nD) 19\nYour choice : ")
		fmt.Scan(&ans2)
		if ans2 == "c" || ans2 == "C" || ans2 == "17" {
			time.Sleep(580 * time.Millisecond)
			fmt.Println("\nBravo! you got it right")
			score++
		} else {
			time.Sleep(580 * time.Millisecond)
			fmt.Println("\nWrong ! the answer is option C : 17")
		}

		//ques 3

		time.Sleep(580 * time.Millisecond)
		fmt.Println("\nQ3 :\nWhich data structure follows FIFO (First In, First Out) ? ")
		time.Sleep(580 * time.Millisecond)
		fmt.Print("\nA) Stack\nB) Queue\nC) Tree\nD) Graph\nYour choice : ")
		fmt.Scan(&ans3)
		if ans3 == "B" || ans3 == "b" || ans3 == "Queue" || ans3 == "queue" {
			time.Sleep(580 * time.Millisecond)
			fmt.Println("\nBravo! you got it right")
			score++
		} else {
			time.Sleep(580 * time.Millisecond)
			fmt.Println("\nWrong ! the answer is option B : Queue")
		}

		//scoreboard

		time.Sleep(580 * time.Millisecond)
		fmt.Printf("\nYou scored %d/3\n", score)
		time.Sleep(580 * time.Millisecond)
		switch score {
		case 1:
			fmt.Println("\nTry again...")
		case 2:
			fmt.Println("\nNice !")
		case 3:
			fmt.Println("\nTopper !")
		default:
			fmt.Println("\nStudy harder ! Better luck next time...")
		}
	} else if yes_no == "n" || yes_no == "N" {
		fmt.Println("\nNo issues, restart the program when you want to start !")
	} else {
		fmt.Println("\nPlease enter y or n... ")
	}

	time.Sleep(580 * time.Millisecond)
	fmt.Println("\n-- Thank You for using --\n")
}
