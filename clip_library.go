//go:build ignore

package main

import "fmt"

type Clip struct {
	name     string
	duration int
	isEdited bool
}

func main() {
	var user_clip_detail []Clip
	name, duration_minute, duration_second, isedited_yes, duration, isedited := " ", 0, 0, " ", 0, false
	y_n := " "
	//structure loading

	for {

		fmt.Print("\nEnter name of clip, format (clip_name or clipname) : ")
		fmt.Scan(&name)

		fmt.Print("\nEnter minute and seconds for duration of clip, format (minute seconds) : ")
		fmt.Scan(&duration_minute, &duration_second)

		fmt.Print("\nIs the clip edited ? false/true : ")
		fmt.Scan(&isedited_yes)
		if isedited_yes == "y" || isedited_yes == "Y" {
			isedited = true
		} else if isedited_yes != "n" && isedited_yes != "N" {
			fmt.Println("\nplase enter a valid value...\nfor now the status will be recorded as 'false' meaning not edited")
		}

		duration = (duration_minute * 60) + duration_second
		user_clip_detail = append(user_clip_detail, Clip{name, duration, isedited})

		fmt.Print("\nDo you want to add another clip to databse? y/n : ")
		fmt.Scan(&y_n)
		if y_n == "n" || y_n == "N" {
			break
		}

	}

edit_loop:
	for {
		fmt.Print("\nDo you want to edit clips ? ")
		fmt.Scan(&y_n)
		if y_n == "y" || y_n == "Y" {

			//structure value update

			choice, clip_name := " ", " "
			for {
				fmt.Println("Your exisiting data : ")
				fmt.Printf("\n%+v \n", user_clip_detail)
				fmt.Print("\nWhat would you like to edit ? : \n1. Clip Name \n2. Duration \n3. Edited / Not Edited \nYour choice : ")
				fmt.Scan(&choice)
				if choice != "1" && choice != "2" && choice != "3" {
					fmt.Println("Please enter a valid value when asked for choice...")
					continue
				}
				fmt.Println("\nPlease enter the name of clip to edit : ")
				fmt.Scan(&clip_name)

			scann_loop:
				for index, value := range user_clip_detail {
					if value.name == clip_name {
						switch choice {
						case "1":
							fmt.Print("\nEnter name of clip, format (clip_name or clipname) : ")
							fmt.Scan(&name)
							user_clip_detail[index].name = name

							break scann_loop
						case "2":
							fmt.Print("\nEnter minute and seconds for duration of clip, format (minute seconds) : ")
							fmt.Scan(&duration_minute, &duration_second)
							duration = (duration_minute * 60) + duration_second

							user_clip_detail[index].duration = duration
							break scann_loop
						case "3":
							fmt.Print("\nIs the clip edited ? y/n : ")
							fmt.Scan(&isedited_yes)
							if isedited_yes == "y" || isedited_yes == "Y" {
								user_clip_detail[index].isEdited = true
							} else if isedited_yes != "n" && isedited_yes != "N" {
								fmt.Println("\nPlease enter either y or n ... \nfor now default status will be kept 'false' meaning not edited")
							}
							break scann_loop
						}
						fmt.Println("Changes saved : ")
						fmt.Printf("\n%+v \n", user_clip_detail[index])
					}
				}
				fmt.Println("\nUsing a loop to print structure values...")
				for _, values := range user_clip_detail {
					fmt.Printf("\n%+v \n", values)
				}
				fmt.Println()

				fmt.Println("\nPrinting structure values without loop...")
				fmt.Printf("\n%+v \n", user_clip_detail)
				fmt.Println()
				fmt.Print("\nDo you want to edit more clips ? y/n : ")
				fmt.Scan(&y_n)
				if y_n == "n" || y_n == "N" {
					break edit_loop
				}
			}
		} else if y_n == "n" || y_n == "N" {
			break
		} else {
			fmt.Println("\nPlease enter either yes (y) or no (n)...")
		}
	}

	fmt.Println("\nThank you for using ! ")
}
