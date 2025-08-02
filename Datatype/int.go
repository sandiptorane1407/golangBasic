package main

import (
	"fmt"
	"sync"
	"unsafe"
)

type data struct {
	number *int
}

var mu sync.RWMutex

func main() {
	var a int = 89
	b := 95
	fmt.Println("value of a is", a, "and b is", b)
	fmt.Printf("type of a is %T, size of a is %d", a, unsafe.Sizeof(a))   // type and size of a
	fmt.Printf("\ntype of b is %T, size of b is %d", b, unsafe.Sizeof(b)) // type and size of b

	d := data{number: &b}
	mu.Lock()
	b = 100
	mu.Unlock()
	fmt.Println("d", *d.number)
	d.number = &a
	fmt.Println("d", *d.number)
}
