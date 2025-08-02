package main

import (
	"fmt"
	"log"
	"reflect"
	"sort"
	"time"

	"golangBasic/Struct/computer"
)

var items = []*computer.Person{
	{Name: time.Now().Format(time.RFC3339), Age: 25},
	{Name: time.Now().Add(time.Minute + 1).Format(time.RFC3339), Age: 75},
	{Name: "Alice", Age: 75},
	{Name: "Bob", Age: 75},
	{Name: "Alice", Age: 75},
	{Name: "Bob", Age: 25},
	{Name: "Colin", Age: 25},
	{Name: "Elizabeth", Age: 25},
}

func main() {
	orderBy := "name"
	orderType := "asc"
	valueType := reflect.TypeOf(items[0])
	fmt.Printf("value_type %+v", valueType)
	var field reflect.StructField

	for i := 0; i < valueType.Elem().NumField(); i++ {
		if valueType.Elem().Field(i).Tag.Get("db") == orderBy {
			field = valueType.Elem().Field(i)
			break
		}
	}
	fmt.Printf("field %+v", field)

	if field.Name == "" {
		log.Println("order by not found:", orderBy)
	}

	start := time.Now()
	// sort the data w.r.t field (orderBy) as we are manipulating data
	sort.SliceStable(items, func(i, j int) bool {
		v1 := reflect.ValueOf(items[i]).Elem().FieldByName(field.Name)
		v2 := reflect.ValueOf(items[j]).Elem().FieldByName(field.Name)
		if orderType == "asc" {
			return v1.String() < v2.String()
		}
		return v1.String() > v2.String()
	})

	for i, _ := range items {
		items[i].Index = i
	}

	time.Sleep(time.Minute * 1)

	fmt.Println("execution time:", time.Since(start))

	for _, item := range items {
		fmt.Printf("%+v", item)
	}
}
