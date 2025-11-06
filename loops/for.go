package main

import "fmt"

// Go has only for loop
func main() {
	//i := 1
	//for i <= 10 {
	//	fmt.Println(i)
	//	i++
	//}

	//for i := 0; i <= 3; i++ {
	//	if i == 1 {
	//		continue
	//	}
	//	fmt.Println(i)
	//}
	for i := range 5 {
		fmt.Println(i)
	}
}
