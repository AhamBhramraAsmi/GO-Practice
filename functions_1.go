//go:build ignore

package main

import "fmt"

func toSeconds(min, sec int) int {
	total := (min * 60) + sec
	return total
}
func toMinSec(total int) (int, int) {
	total_min, total_sec := total/60, total%60
	return total_min, total_sec
}
func formatTime(total int) string {
	total_min, total_sec := toMinSec(total)
	return fmt.Sprintf("%02d:%02d", total_min, total_sec)
}

func main() {
	m, s := 0, 0
	fmt.Print("\nEnter minute and seconds : ")
	fmt.Scan(&m, &s)

	//toSeconds

	fmt.Println("\nTime converted into Seconds -----")
	total := toSeconds(m, s)
	fmt.Println()
	fmt.Printf("\nGiven time converted into Seconds : %d", total)

	//toMinSec

	fmt.Println()
	fmt.Println("\nTime converted into Minute and Seconds -----")
	min, sec := toMinSec(total)
	fmt.Println()
	fmt.Printf("\nMin : %d  Sec : %d ", min, sec)

	//formatTime

	fmt.Println()
	fmt.Println("\nTime converted into format -----")
	fmt.Println()
	fmt.Println(formatTime(total))

}
