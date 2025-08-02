// This program will print the sum of the squares and cubes of the individual digits of a number.
package main

import (
	"fmt"
)

func squaresSum(number int, squarech chan int, err chan error) {
	sum := 0
	for number != 0 {
		digit := number % 10
		sum = sum + (digit * digit)
		number /= 10
	}
	squarech <- sum
	err <- nil
}

func cubesSum(number int, cubech chan int, err chan error) {
	sum := 0
	for number != 0 {
		digit := number % 10
		sum = sum + (digit * digit * digit)
		number /= 10
	}
	cubech <- sum
	err <- nil
}

func main() {
	num := 234
	squarech := make(chan int)
	cubech := make(chan int)
	squarechError := make(chan error)
	cubechError := make(chan error)
	go squaresSum(num, squarech, squarechError)
	go cubesSum(num, cubech, cubechError)
	squares, err1, cubes, err2 := <-squarech, <-squarechError, <-cubech, <-cubechError // receive data from squarech and cubech
	fmt.Println("err1:", err1, "err2:", err2)
	fmt.Println("sum =", squares+cubes)
}
