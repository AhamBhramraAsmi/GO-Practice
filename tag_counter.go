//go:build ignore

package main

import "fmt"

func main() {
	choice, index := 0, 0
	tags := make(map[string]int)
	fmt.Println("\n-- Welcome to tag counter --")
mainLoop:
	for {
		fmt.Print("\n\n--MENU--\n\n1. Tag Collection\n2. Tag Display\n3. Tag check\n4. Delete Tag \n5. Exit \nYour choice : ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			tagCollection(&tags, &index)
		case 2:
			tag_display(&tags)
		case 3:
			checkTag(&tags)
		case 4:
			tagDelete(&tags)
		case 5:
			fmt.Println("\nExiting program...")
			fmt.Println()
			break mainLoop
		}
	}
}

func tagCollection(m *map[string]int, index *int) {
	word, discard_word := "", ""
	for {
		fmt.Print("\nEnter the word : ")
		fmt.Scan(&word)

		if word == "x" {
			break
		}
		_, ok := (*m)[word]
		if ok == true {
			fmt.Println("\nPlease enter a unique word ...")
			discard_word = "no word"
		}
		if discard_word == "" {
			(*m)[word] = *index
			*index++
		}
		discard_word = ""
	}
}

func tag_display(m *map[string]int) {
	if len(*m) == 0 {
		fmt.Println("\nEmpty list...")
	} else {
		for k, v := range *m {
			fmt.Printf("\nkey : %s ,Value : %d\n", k, v)
		}
	}
}

func checkTag(m *map[string]int) {
	searchWord := ""
	if len(*m) == 0 {
		fmt.Println("\nList empty....")
	} else {
		fmt.Print("\nEnter word to search : ")
		fmt.Scan(&searchWord)
		_, ok := (*m)[searchWord]
		if ok == false {
			fmt.Printf("\nTag not found....")
		} else {
			fmt.Printf("\nTag found ! \n\nTag : %s | Index : %d ", searchWord, (*m)[searchWord])
		}
	}
}

func tagDelete(m *map[string]int) {
	searchWord := ""
	if len(*m) == 0 {
		fmt.Println("\nList empty....")
	} else {
		fmt.Print("\nEnter tag to delete : ")
		fmt.Scan(&searchWord)
		_, ok := (*m)[searchWord]
		if ok == false {
			fmt.Printf("\nTag not found....")
		} else {
			delete(*m, searchWord)
		}
	}
}
