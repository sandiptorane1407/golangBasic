package main

import (
	"fmt"
	"strings"
)

type Currency struct {
	name string
	value float64
}

func main(){
  	a := [5]int{21,22,23,24,25}
	var b []int = a[1:4] //create slice from a[1] to a[3]
	fmt.Println(b)

	c := []int{6,7,8}
	fmt.Println(c)
	for i := range b{
		b[i]++
	}
	fmt.Println("after modifying slice b it reflect in main arr a")
	fmt.Println("b=",b)
	fmt.Println("a=",a)

	var str= []string{"a","b"}

	fmt.Println(GetCommaSeparatedQuotedString(strings.Join(str,",")))

	currency := []Currency {
		{
			name:  "test1",
			value: 1.58875,
		},
		{
			name:  "test2",
			value: 0,
		},
		{
			name: "test3",
			value: 5.65845,
		},
		{
			name:  "test2",
			value: 0.0,
		},
	}

	type collection struct{
		key string
		value float64
	}
	var collections []collection
    fmt.Println("currency before delete:",currency)
	currency= removeDefects(currency)
	for _,val:= range currency{
		collections = append(collections,collection{
			key:   val.name,
			value: val.value,
		})
	}
	fmt.Println("collection",collections)
	fmt.Println("currency:",currency)

}

func removeDefects(currency []Currency)[]Currency{
	var newCurrencty []Currency
	for _,val:= range currency{
		if val.value==0{
			continue
		}
		newCurrencty = append(newCurrencty,val)
	}
	return newCurrencty
}

func GetCommaSeparatedQuotedString(id string) string {
	var quotedIDs string
	idSplit := strings.Split(id, ",")

	for idx, id := range idSplit {
		if idx == len(idSplit)-1 {
			quotedIDs += "'" + id + "'"
			break
		}
		quotedIDs += "'" + id + "',"
	}

	return quotedIDs
}
