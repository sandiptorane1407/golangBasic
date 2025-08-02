package main

func main() {
	months := 0
	interestPer := 13.00 / 12
	amount := 776000.0

	for {
		amount = amount + ((amount * interestPer) / 100)
		amount = amount - 16000
		months++
		println("amount is ", int(amount), "after month:", months)
		if amount <= 0 {
			break
		}
	}

}
