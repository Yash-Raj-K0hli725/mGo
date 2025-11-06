package main

import "fmt"

func main() {
	increament := getCloser()
	fmt.Println(increament())
	fmt.Println(increament())
	fmt.Println(increament())

}

func getCloser() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
