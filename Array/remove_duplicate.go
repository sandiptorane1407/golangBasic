package main

import (
	"fmt"
)

func dedup1(s []uint32) []uint32 {
	if len(s) < 2 {
		return s
	}
	tmp := make([]uint32, 0, len(s))

	for i := 0; i < len(s)-1; i++ {
		// If current is not equal to next then store the current
		if s[i] == s[i+1] {
			continue
		}
		tmp = append(tmp, s[i])
	}

	// The last must be stored
	// Note that if it was repeated, the duplicates are NOT stored before
	tmp = append(tmp, s[len(s)-1])

	return tmp
}

func main() {
	// remove duplicate from sorted array
	arr := []uint32{1, 1, 3, 3, 5, 5, 6, 6}

	fmt.Println("array after removal", dedup1(arr))
}
