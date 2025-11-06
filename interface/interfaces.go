package main

import "fmt"

func main() {
	xpayment := payment{
		gateway: paypal{},
	}
	xpayment.makePayment(200)
}

type payment struct {
	gateway paymenter
}

func (p payment) makePayment(a float32) {
	p.gateway.pay(a)
}

// using interface to create a flexible code for struct gateway
type paymenter interface {
	pay(amount float32)
}

type razorpay struct {
}

func (p razorpay) pay(a float32) {
	fmt.Println("making payment using razor pay", a)
}

type stripe struct {
}

func (p stripe) pay(a float32) {
	fmt.Println("making payment using stripe", a)
}

type paypal struct {
}

func (p paypal) pay(a float32) {
	fmt.Println("making payment using paypal", a)
}
