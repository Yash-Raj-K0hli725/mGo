package main

import "fmt"

func main() {
	mPrint("yash", "raj", "kohli")
	fmt.Println("sum is", getSum(123, 143, 546, 11, 345, 33))
}

func mPrint(stuff ...string) {
	for _, i := range stuff {
		fmt.Println(i)
	}
}
func getSum(nums ...int) int {
	var sum int = 0
	for _, x := range nums {
		sum += x
	}
	return sum
}
