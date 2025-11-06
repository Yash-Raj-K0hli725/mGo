package main

import "fmt"

func main() {
	age := 19

	if age >= 50 {
		fmt.Println("Elder")
	} else if age >= 18 {
		fmt.Println("Adult")
	} else {
		fmt.Println("Kid")
	}
}
