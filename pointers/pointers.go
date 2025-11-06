package main

import "fmt"

func main() {
	num := 2
	changeNum(&num)
	fmt.Println("after change num in main", num)
}

//func changeNum(num int) {
//	num = 5
//	fmt.Println("in ChangeNum", num)
//	fmt.Println("memory address", &num)
//}

func changeNum(num *int) {
	*num = 5
	fmt.Println("changed value", *num)
}
