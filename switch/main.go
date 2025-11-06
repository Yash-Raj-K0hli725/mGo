package main

import (
	"fmt"
	"time"
)

func main() {
	//i := 3
	//switch i {
	//case 1:
	//	fmt.Println("one")
	//case 2:
	//	fmt.Println("two")
	//case 3:
	//	fmt.Println("three")
	//default:
	//	fmt.Println("other")
	//}
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("weekdays")
	default:
		fmt.Println("work days")
	}
	guess := func(i interface{}) {
		switch i.(type) {
		case int:
			fmt.Println("type is int")
		case string:
			fmt.Println("type is string")
		case float64, float32:
			fmt.Println("type is float")
		case bool:
			fmt.Println("type is bool")
		default:
			fmt.Println("unknown")
		}
	}

	guess([2]int{})

}
