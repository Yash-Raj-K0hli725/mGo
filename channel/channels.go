package main

import (
	"fmt"
	"time"
)

func main() {
	//numChan := make(chan int)
	//go processNum(numChan)
	//for i := range 120 {
	//	//numChan <- rand.IntN(100)
	//	numChan <- i
	//}
	result := make(chan int)
	go sum(result, 10, 5)
	rs := <-result
	fmt.Println("this is sum ", rs)

	runBlock := make(chan bool)
	go runBlocking(runBlock)
	<-runBlock // this creates run blocking same as waitGroup

}

//func processNum(numChan chan int) {
//	fmt.Println("processing number", <-numChan)
//}

func processNum(numChan chan int) {

	for num := range numChan {
		fmt.Println(time.Second * time.Duration(num))
		time.Sleep(time.Second)
	}
}

func sum(result chan int, a int, b int) {
	result <- a + b
}

func runBlocking(done chan bool) {
	defer func() { done <- true }() //this function will be automatically called when the function ends
	fmt.Println("Processing...")
	time.Sleep(time.Second * 5)
}
