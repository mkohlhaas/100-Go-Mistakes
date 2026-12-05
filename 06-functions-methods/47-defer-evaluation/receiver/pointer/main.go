package main

import "fmt"

type Struct struct {
	id string
}

// pointer receiver
func (s *Struct) printStruct() {
	fmt.Println(s.id)
}

// prints "bar"
func main() {
	s := &Struct{id: "foo"}
	defer s.printStruct()
	s.id = "bar"
}
