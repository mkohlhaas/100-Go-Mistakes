package main

func convertEmptySlice(foos []int) []int {
	bars := make([]int, 0)

	for i := range foos {
		bars = append(bars, i)
	}
	return bars
}

func convertGivenCapacity(foos []int) []int {
	bars := make([]int, 0, len(foos))

	for i := range foos {
		bars = append(bars, i)
	}
	return bars
}

func convertGivenLength(foos []int) []int {
	bars := make([]int, len(foos))

	for i := range foos {
		bars[i] = i
	}
	return bars
}
