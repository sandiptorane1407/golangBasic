package main

import (
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/types/known/structpb"
)

func main() {
	data := []byte(`{"key":"value"}`)

	var v map[string]interface{}

	fmt.Print("map before:", v)
	err := json.Unmarshal(data, &v)

	fmt.Print("error:", err, "map:", v)

	res, err := structpb.NewStruct(v)
	if err != nil {
		fmt.Println("structpb error:", err)
		return
	}

	res2, err := structpb.NewStruct(nil)
	if err != nil {
		fmt.Println("structpb error:", err)
		return
	}

	MapData := res2.AsMap()
	if MapData == nil {
		fmt.Println("map is nil")
	} else {
		fmt.Println("map is not nil")
	}

	var map3 map[string]any
	if map3 == nil {
		fmt.Println("map3 is nil")
	} else {
		fmt.Println("map3 is not nil")
	}

	fmt.Println("res:", res, "res2", MapData, "map3", map3)
}
