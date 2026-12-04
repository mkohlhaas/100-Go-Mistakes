package main

import (
	"fmt"
)

func main() {
	var s []string

	{
		// No Initialization
		log(1, s) // 1: empty=true	nil=true

		s = []string(nil)
		log(2, s) // 2: empty=true	nil=true
	}

	{
		// With Initialization
		s = []string{}
		log(3, s) // 3: empty=true	nil=false

		s = make([]string, 0)
		log(4, s) // 4: empty=true	nil=false
	}
}

func log(i int, s []string) {
	fmt.Printf("%d: empty=%t\tnil=%t\n", i, len(s) == 0, s == nil)
}
