package main

import (
	document "github.com/DanielFillol/Document"
	"log"
	"regexp"
)

func main() {
	pan := "SDRVP8571J"
	cpf := "955.243.615-03" // Valid CPF
	cnpj := "12.345.678/0001-95"

	log.Println("is valid pan:", isValidTaxId("IN", pan))
	log.Println("is valid cpf:", isValidTaxId("BR", cpf))
	log.Println("is valid cnpj:", isValidTaxId("BR", cnpj))
}

func isValidTaxId(countryCode, taxID string) bool {
	switch countryCode {
	case "IN":
		return validatePAN(taxID)

	case "BR":
		return document.ValidateCPF(taxID) || document.ValidateCNPJ(taxID)
	}

	log.Println("invalid country")

	return false
}

// validate tan or pan
func validatePAN(taxID string) bool {
	panExp := "[A-Z]{5}[0-9]{4}[A-Z]{1}"

	pr := regexp.MustCompile(panExp)

	return pr.MatchString(taxID)
}
