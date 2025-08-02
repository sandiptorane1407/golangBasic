package main

import "fmt"

type PricingData struct {
	Amount int
}

type settlement struct {
	id      string
	pricing *PricingData
}

func (p *PricingData) GetAmount() int {
	if p != nil {
		return p.Amount
	}

	return 0
}

func main() {
	s := &settlement{id: "123", pricing: &PricingData{100}}
	fmt.Println("struct", s)
	fmt.Println("id", s.id, "amount", s.pricing.GetAmount())
	s.pricing = nil
	fmt.Println("id", s.id, "amount", s.pricing.GetAmount())
	fmt.Println("success")
}
