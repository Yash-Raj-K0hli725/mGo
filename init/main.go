package main

import (
	"fmt"
	_ "fmt"
)

func main() {
	fmt.Println("Hello World")
	fmt.Println(1)
	fmt.Println(1.2)
	fmt.Println(true)
	var name = "some stuff"        //normal syntax
	shortHandName := "\tsome name" //shortHand syntax

	//price := 20.4  //type is float64
	fmt.Println(name+shortHandName+"\t\"host\" is "+HOST, PORT)
}

const (
	PORT = 5050
	HOST = "localhost"
)
