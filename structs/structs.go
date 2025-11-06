package main

import (
	"fmt"
	"time"
)

func main() {
	//struct already dereference itself
	order := createNewOrder("xyz", 200.55, "Paid")
	fmt.Println(order.status)
	fmt.Println(order)

	tempStruct := struct {
		name    string
		age     int
		isAdult bool
	}{"Yash", 21, true} //W golang

	fmt.Println(tempStruct)
}

type order struct {
	id        string
	amount    float64
	status    string
	createdAt time.Time //nano seconds precision
	customer            //this is called struct embedding
}

type customer struct {
	name  string
	phone int
}

func createNewOrder(id string, amount float64, status string) *order {
	customer := customer{"Yash", 6396744952}
	return &order{
		id:       id,
		amount:   amount,
		status:   status,
		customer: customer,
	}
}
