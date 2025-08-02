package main

import (
	"fmt"
	"log"
	"math"
)

// roundToDecimal rounds a float64 to 2 decimal places.
func roundToDecimal(value float64, decimalPlaces float64) float64 {
	shift := math.Pow(10, decimalPlaces) // 2 represents the number of decimal places
	floor := math.Floor(value*(shift)) / (shift)
	log.Println("floor value", floor, "of", value)
	return math.Round(value*(shift)) / (shift)
}

func main() {
	// Given values
	A := 123.46
	B := 789.25
	C := 345.67
	fx := 5.23456786 // Example with an unknown number of decimal places

	log.Println("log a", A*fx)
	log.Println("log B", B*fx)
	log.Println("log C", C*fx)
	roundA := roundToDecimal(A*fx, 2)
	roundB := roundToDecimal(B*fx, 2)
	roundC := roundToDecimal(C*fx, 2)
	log.Println("round a", roundA)
	log.Println("round B", roundB)
	log.Println("round C", roundC)

	// Calculate final1 by accumulating before rounding
	final1 := roundToDecimal(roundToDecimal(A*fx, 2)+roundToDecimal(B*fx, 2)+roundToDecimal(C*fx, 2), 2)

	// Calculate final2 by rounding after summing
	final2 := roundToDecimal((A+B+C)*fx, 2)

	// Display results
	fmt.Printf("Final1: %.3f\n", final1)
	fmt.Printf("Final2: %.3f\n", final2)
	fmt.Printf("Final3: %v", roundToDecimal(7.97/1.0, 2))

	fmt.Printf("roundoff: %v", math.Round(0.004945606*100)/100)
}
