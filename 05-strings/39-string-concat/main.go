package main

import "strings"

func concat1(parts []string) string {
	s := ""
	for _, part := range parts {
		s += part // ⚠️ using string += string in a loop is inefficient [default]
	}
	return s
}

func concat2(parts []string) string {
	sb := strings.Builder{}
	for _, part := range parts {
		_, _ = sb.WriteString(part)
	}
	return sb.String()
}

func concat3(parts []string) string {
	totalLen := 0

	// for i := range parts {
	// 	totalLen += len(parts[i])
	// }
	// The version above uses an index it never reads and re-indexes the
	// slice (parts[i]) on every iteration, adding an unnecessary bounds
	// check. The idiomatic form binds the element directly with `for _,
	// part := range parts`, avoiding both the unused index and the extra
	// index operation.
	for _, part := range parts {
		totalLen += len(part)
	}

	sb := strings.Builder{}
	sb.Grow(totalLen)
	for _, part := range parts {
		_, _ = sb.WriteString(part)
	}
	return sb.String()
}
