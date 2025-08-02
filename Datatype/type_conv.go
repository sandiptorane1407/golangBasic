package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Data struct {
	Name  string
	Value string
}

func main() {
	a := 100
	b := 64.8
	sum := a + int(b) // b is type casted
	fmt.Println(sum)
	var data Data
	s := `{}`

	err := json.Unmarshal([]byte(s), &data)
	if err != nil {
		log.Fatalln("unmarshall error:", err)
	}
}
