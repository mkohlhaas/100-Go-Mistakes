package main

import "fmt"

type customer struct {
	balance float64
}

func (c customer) add(v float64) {
	c.balance += v // ⚠️ ineffective assignment to field customer.balance [default]
}

func main() {
	c := customer{balance: 100.}
	c.add(50.)
	fmt.Printf("balance: %.2f\n", c.balance) // balance: 100.00
}
