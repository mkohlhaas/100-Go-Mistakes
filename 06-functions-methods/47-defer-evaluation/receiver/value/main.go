package main

import "fmt"

type Struct struct {
	id string
}

// value receiver
func (s Struct) print() {
	fmt.Println(s.id)
}

// prints "foo"
func main() {
	s := Struct{id: "foo"}
	defer s.print()
	s.id = "bar"
}
