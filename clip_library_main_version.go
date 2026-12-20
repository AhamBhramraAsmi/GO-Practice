//go:build ignore

package main

import (
	"fmt"
)

type Clip_Library struct {
	name     string
	duration int
	isEdited bool
}

func clip_add(list []Clip_Library) []Clip_Library {
	message := ""
	name, duration_min, duration_sec, isedited_Status, isEdited, duration, yn := "", 0, 0, "", false, 0, ""
	for {
		fmt.Println("\n-- Starting Clip addition --")
		//unique clip hi enter hone chahiye uske liye mechanism dalna baaki hai

		for {
			fmt.Print("\nEnter clip name : ")
			fmt.Scan(&name)
			message = ""
			for _, value := range list {
				if value.name == name {
					fmt.Println("\nName already exists, please enter a unique name")
					message = "duplicate found"
					break
				}
			}
			if message != "duplicate found" {
				break
			}

		}
		fmt.Print("\nEnter the minutes part of the duration : ")
		fmt.Scan(&duration_min)
		fmt.Print("\nEnter the seconds part of the duration : ")
		fmt.Scan(&duration_sec)
		isEdited = false
		for {
			fmt.Print("\nEnter clip's editing status in y/n : ")
			fmt.Scan(&isedited_Status)
			if isedited_Status == "y" || isedited_Status == "Y" {
				isEdited = true
				break
			} else if isedited_Status != "n" && isedited_Status != "N" {
				fmt.Println("\nPlease enter a valid value, for now the status is stored as 'false' ")
			} else if isedited_Status == "n" || isedited_Status == "N" {
				break
			}
		}
		duration = (duration_min * 60) + duration_sec
		list = append(list, Clip_Library{name, duration, isEdited})

		for {

			fmt.Print("\nAnother one ? y/n ")
			fmt.Scan(&yn)

			if yn == "n" || yn == "N" {
				break
			} else if yn == "y" || yn == "Y" {
				break
			} else {
				fmt.Println("Please enter a valid value...")
			}
		}
		if yn == "n" || yn == "N" {
			break
		} else if yn == "y" || yn == "Y" {
			continue
		}
	}
	return list
}
func clip_show(list []Clip_Library) {
	fmt.Println("\n-- Starting Clip Showcase --")
	for _, value := range list {
		fmt.Println("\n", value)
	}
	fmt.Println("\n-- Ending Clip Showcase --")
}
func clip_edit(list []Clip_Library) []Clip_Library {
	choice := 0
	name, duration_min, duration_sec, isedited_Status, isEdited, duration, yn, clipname, clipindex := "", 0, 0, "", false, 0, "", "", 0

	//clip searching
loop:
	for {
		fmt.Print("\nEnter Clip name to search : ")
		fmt.Scan(&clipname)

		for index, value := range list {
			if value.name == clipname {
				fmt.Println("\nClip found !")
				fmt.Printf("\n%+v\n", value)
				clipindex = index
				break loop
			}
		}
		fmt.Println("\nClip not found")
	}
	//time

	tot := list[clipindex].duration
	sec := tot % 60
	min := tot / 60

	//loop for menu

	for {
		fmt.Print("\n-- MENU --\n\n1. Clip Name\n2. Clip Duration\n3. Clip Edit Status\n4. Total Duration (total duration includes sum of duration of all clips present in this dataset) \n5. Exit\nYour choice : ")
		fmt.Scan(&choice)
		if choice == 5 {
			break
		} else if choice == 1 {
			fmt.Print("\nEnter clip name : ")
			fmt.Scan(&name)
			list[clipindex].name = name
		} else if choice == 2 {
			for {
				yn = ""
				fmt.Print("\nDo you want to edit minutes or seconds ? m/s/b(for editing both at once) : ")
				fmt.Scan(&yn)
				if yn == "m" || yn == "M" {
					fmt.Print("\nEnter the minutes part of the duration : ")
					fmt.Scan(&duration_min)
					min = duration_min
					list[clipindex].duration = ((min * 60) + sec)

				} else if yn == "s" || yn == "S" {
					fmt.Print("Enter the seconds part of the duration : ")
					fmt.Scan(&duration_sec)
					sec = duration_sec
					list[clipindex].duration = ((min * 60) + sec)

				} else if yn == "b" || yn == "B" {
					m, s := 0, 0
					fmt.Print("Enter minute and second (m s) : ")
					fmt.Scan(&m, &s)
					total := ((m * 60) + s)
					list[clipindex].duration = total
				}
				break
			}
		} else if choice == 3 {
			fmt.Print("\nEnter clip edit status y/n : ")
			fmt.Scan(&isedited_Status)
			if isedited_Status == "y" || isedited_Status == "Y" {
				isEdited = true
				list[clipindex].isEdited = isEdited
			}
		} else if choice == 4 {
			fmt.Print("\nEnter total duration : ")
			fmt.Scan(&duration)
			list[clipindex].duration = duration
		} else {
			fmt.Println("\nPlease enter a valid value...")
		}
		yn = ""
		fmt.Print("\nDo you want to edit more? y/n : ")
		fmt.Scan(&yn)
		if yn == "n" || yn == "N" {
			break
		}
	}
	return list
}

func main() {
	fmt.Println("\n-- Welcome to clip library --")
	choice, tot_dur := 0, 0
	var Clip []Clip_Library
outerloop:
	for {
		fmt.Print("\n-- MENU --\n\n1. Add Clip\n2. Show Clips\n3. Clip Edit\n4. Total Duration\n5. Exit\nYour choice : ")
		fmt.Scan(&choice)
		switch choice {
		case 1:
			Clip = clip_add(Clip)
		case 2:
			clip_show(Clip)
		case 3:
			Clip = clip_edit(Clip)
		case 4:
			tot_dur = 0
			for _, value := range Clip {
				tot_dur += value.duration
			}
			fmt.Println("\nTotal duration : ", tot_dur, "seconds")
		case 5:
			fmt.Println("\nExiting program....")
			fmt.Println()
			break outerloop
		default:
			fmt.Println("\nPlease enter a valid value....")
		}
	}
}
