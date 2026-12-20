//go:build ignore

package main

import "fmt"

func main() {
	nums := [3]int{1, 2, 3}
	slc := []int{1, 2, 3}

	//modifyArray
	//array gets copied, so original will not change
	fmt.Println("\nArray before function call : ", nums)
	modifyArray(nums)
	fmt.Println("\nAfter modifyArray call array : ", nums)

	//modifySlice with append
	//elements are shared so s[0] change shows up, but the append does not
	fmt.Println("\nSlice before function call : ", slc)
	modifySlice(slc)
	fmt.Println("\nAfter modifySlice call array : ", slc)

	//returned slice has to be stored back, then the append shows up
	slc = modifySlice(slc)
	fmt.Println("\nAfter append : ", slc)

	//printing slices :
	//[a:b] starts at a and stops before b
	fmt.Println("\nSlice 1 : ", slc[1:3])
	fmt.Println("\nSlice 2 : ", slc[:2])
	fmt.Println("\nSlice 3 : ", slc[1:])

	//modifyArray pointer
	//address is sent, so the original array changes
	fmt.Println("\nArray before function call : ", nums)
	modifyArrayPtr(&nums)
	fmt.Println("\nAfter modifyArrayPtr call array : ", nums)
	fmt.Println()

}

//copy of the array comes in, change stays inside
func modifyArray(arr [3]int) {
	arr[0] = 999
}

//copy of the slice comes in, but it points to the same elements
func modifySlice(s []int) []int {
	s[0] = 999
	s = append(s, 4)
	return s
}

//address of the array comes in, no * needed for arrays
func modifyArrayPtr(arrptr *[3]int) {
	arrptr[0] = 101 //0101 was octal (65), so no zero in front
}
