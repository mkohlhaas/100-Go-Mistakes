package main

import (
	jsonV1 "encoding/json"
	jsonV2 "encoding/json/v2"
	"fmt"
)

type customer struct {
	ID         string
	Operations []float32
}

func main() {
	nilSlice := []float32(nil) // the same: var nilSlice []float32
	emptySlice := make([]float32, 0)

	fmt.Println("nil slice:", nilSlice, "  isNil:", nilSlice == nil)
	fmt.Println("empty slice:", emptySlice, "isNil:", emptySlice == nil)

	customer1 := customer{ID: "foo", Operations: nilSlice}
	customer2 := customer{ID: "bar", Operations: emptySlice}

	fmt.Println()

	{
		fmt.Println("=== encoding/json v1 ===")
		fmt.Println()

		b1, _ := jsonV1.Marshal(customer1)
		fmt.Println("nil slice:  ", string(b1))
		b1, _ = jsonV1.Marshal(customer2)
		fmt.Println("empty slice:", string(b1))
	}

	fmt.Println()

	{
		fmt.Println("=== encoding/json v2 ===")
		fmt.Println()

		b2, _ := jsonV2.Marshal(customer1)
		fmt.Println("nil slice:  ", string(b2))
		b2, _ = jsonV2.Marshal(customer2)
		fmt.Println("empty slice:", string(b2))
		fmt.Println("\nwith FormatNilSliceAsNull(true)")
		b2, _ = jsonV2.Marshal(customer1, jsonV2.FormatNilSliceAsNull(true))
		fmt.Println("nil slice:  ", string(b2))
		b2, _ = jsonV2.Marshal(customer2, jsonV2.FormatNilSliceAsNull(true))
		fmt.Println("empty slice:", string(b2))
	}
}
