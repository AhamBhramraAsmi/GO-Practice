//go:build ignore

package main

import "fmt"

type Clip struct {
	name     string
	duration int
	isEdited bool
}

func main() {
	fmt.Println("\n-- Welcome to Clip Card --")
	Clip1 := Clip{
		name:     "Luna I",
		duration: 21,
		isEdited: true,
	}

	Clip2 := Clip{"Intro", 12, false}
	Clip3 := Clip{name: "Intro", duration: 12}

	fmt.Println("\nPrinting Structure through fmt.Printf : ")
	fmt.Printf("\nStructure printed as follows : \n\n{\n\nClip Name : %s \nDuration : %d \nisEdited : %t\n\n}\n", Clip1.name, Clip1.duration, Clip1.isEdited)

	fmt.Println("\nPrinting structure just using the name of structure : ")
	fmt.Printf("\n%+v \n\n", Clip1)
	fmt.Printf("%+v \n\n", Clip2)
	Clip3.isEdited = true
	fmt.Printf("%+v \n\n", Clip3)
}
