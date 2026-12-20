//go:build ignore

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("\n-- Welcome to Multiplication table --")
	for {
		var table_num_arr []int
		var table_amount, element int
		time.Sleep(700 * time.Millisecond)
		fmt.Print("\nEnter the amount of tables you wanna print : ")
		fmt.Scan(&table_amount)
		time.Sleep(700 * time.Millisecond)
		for i := 0; i < table_amount; i++ {
			fmt.Print("\nEnter number for its table : ")
			fmt.Scan(&element)
			table_num_arr = append(table_num_arr, element)
		}
		if table_num_arr != nil {
			fmt.Println("\nPrinting tables....")
		}
		time.Sleep(700 * time.Millisecond)
		for _, value := range table_num_arr {
			for i := 1; i <= 10; i++ {
				fmt.Printf("\n%d x %d = %d", value, i, i*value)
			}
			time.Sleep(700 * time.Millisecond)
			fmt.Println("\n\n-----------")
			time.Sleep(700 * time.Millisecond)
		}
		yes_no := " "
		fmt.Print("\nDo you wish to continue ? y/n : ")
		fmt.Scan(&yes_no)
		if yes_no == "n" || yes_no == "N" {
			break
		}
	}
	fmt.Println("\n\n-- Thank You for using --\n")

}
