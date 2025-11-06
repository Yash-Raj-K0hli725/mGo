package main

import "fmt"

func main() {
	var numbers [5]int
	numbers[0] = 2
	numbers[1] = 5
	numbers[2] = 3
	numbers[3] = 1
	numbers[4] = 4

	for i := range 5 {
		fmt.Println(numbers[i])
	}
	var names [2]string
	names[0] = "yash"
	fmt.Println(names)

	var mBools [4]bool
	mBools[0] = true
	mBools[1] = true
	fmt.Println(mBools)

	//2D arrays
	var array2D = [2][2]int{{1, 2}, {3, 4}}
	fmt.Println(array2D)
}
