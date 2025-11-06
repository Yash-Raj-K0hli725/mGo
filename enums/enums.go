package main

import "fmt"

// enums are e numerated types
func main() {
	changeOrderStatus(CONFIRMED)
}

func changeOrderStatus(status OrderStatus) {
	fmt.Println("changing order to", status)
}

type OrderStatus string

const (
	RECEIVED  OrderStatus = "RECEIVED"
	CONFIRMED             = "CONFIRMED"
	PREPARE               = "PREPARED"
	CANCELED              = "CANCELED"
	DELIVERED             = "DELIVERED"
)
