package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Buffered channels used to avoid deadlocks and runBlocking
// chan<- send only chanel
// <-chan receive only chanel
func main() {

	block := make(chan string, 5)
	done := make(chan bool)
	go emailSender(block, done)
	//block <- "1@gmail.com"
	//block <- "2@gmail.com"
	//fmt.Println(<-block)
	//fmt.Println(<-block)

	for i := range 10 {
		block <- fmt.Sprintf("%d@gmail.com", i)
	}
	close(block)
	fmt.Println("done sending.")

}

func emailSender(emails chan string, done chan<- bool) {
	defer func() { done <- true }()
	for email := range emails {
		fmt.Println("sending email to", email)
		time.Sleep(time.Second * time.Duration(rand.Intn(5)))
	}
}
