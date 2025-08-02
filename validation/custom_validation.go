package main

import (
	"fmt"
	"github.com/go-playground/validator/v10"
	"log"
	"reflect"
)

// Data struct contains Country
type Data struct {
	Country string `json:"country" validate:"required,iso3166_1_alpha2"`
}

// Address struct contains fields like Line1, City, State, and PostalCode
type Address struct {
	Line1      string `json:"line1"`
	City       string `json:"city"`
	State      string `json:"state" validate:"omitempty,state_iso3166_2_field=Data.Country"`
	PostalCode string `json:"postal_code"`
}

// User struct contains Name, Data (which holds Country), and Address (which holds State)
type User struct {
	Name    string  `json:"name"`
	Data    *Data   `json:"data"`    // Country is nested here
	Address Address `json:"address"` // Address contains State which we want to validate
}

// Custom validator for state based on country (accessing Data.Country)
func validateStateByCountry(fl validator.FieldLevel) bool {
	// Use fl.Top() to get the top-level struct (User)
	field, kind, _, ok := fl.GetStructFieldOKAdvanced2(fl.Top(), fl.Param())
	if !ok {
		log.Println("field not found")
		return false
	}

	// if param's value is non string then return false
	if kind != reflect.String {
		return false
	}

	country := field.String()
	log.Println("param:", fl.Param(), "country", country)

	state := fl.Field().String()

	// Example validation: Check state based on country
	switch country {
	case "US":
		return len(state) == 2 // US state codes are 2 letters (ISO 3166-2)
	case "CA":
		return len(state) == 2 // Canadian province codes are also 2 letters (ISO 3166-2)
	default:
		return true // No specific validation for other countries
	}
}

func main() {
	validate := validator.New()

	// Register custom validators
	_ = validate.RegisterValidation("state_iso3166_2_field", validateStateByCountry)

	// Create an example user with nested Data and Address structs
	user := User{
		Name: "John Doe",
		Data: &Data{
			Country: "US", // Country in the nested Data struct
		},
		Address: Address{
			Line1: "123 Main St",
			City:  "New York",
			State: "NY", // Should pass because "US" state code is 2 letters
		},
	}

	// Validate the User struct
	err := validate.Struct(user)
	if err != nil {
		fmt.Println("Validation failed:", err)
	} else {
		fmt.Println("Validation passed!")
	}

	// Create another user with invalid state
	user2 := User{
		Name: "Jane Doe",
		Data: nil,
		Address: Address{
			Line1: "456 Another St",
			City:  "Los Angeles",
			State: "California", // Invalid, state code for "US" should be 2 letters
		},
	}

	// Validate the second User struct
	err = validate.Struct(user2)
	if err != nil {
		fmt.Println("Validation failed:", err)
	} else {
		fmt.Println("Validation passed!")
	}
}
