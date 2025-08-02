package main

import "fmt"

func Hello() {
	fmt.Println("inside goroutine")
}

// func main(){
// 	go Hello() // did not print anything beacause immediatly goroutine returns and go to next line
// 	fmt.Println("Hello world")
// }
