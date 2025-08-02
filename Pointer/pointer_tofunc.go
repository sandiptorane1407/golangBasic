package main

import (
	"fmt"
	"strings"
)

func modify(val *int){
	*val =200
}

type S struct{
	a string
	b int
}
type T struct {
	s *S
}
func main(){
	b :=100
	a := &b
	fmt.Println("before function call b= ",b)
	str := "Individual"
	fmt.Println(strings.ToUpper(str))
	fmt.Println(strings.ToLower(str))
	modify(a)
	fmt.Println("after function call b= ",b)
}
