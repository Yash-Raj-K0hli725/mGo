package main

import (
	"fmt"
	"time"
)

func main() {
	for i := range 10 {
		go task(i)

		//inline function in go
		//go func() {
		//	fmt.Println(i)
		//}()
	}
	time.Sleep(time.Second * 2)
}

func task(id int) {
	fmt.Print("\ndoing task id ", id)
}
