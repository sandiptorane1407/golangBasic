package Reflect

import (
	"log"
	"reflect"
)

func StructToMap(in any, tagName string) map[string]any {
	out := make(map[string]interface{})

	v := reflect.ValueOf(in)
	if v.Kind() == reflect.Ptr {
		v = reflect.Indirect(v.Elem())
	}

	t := v.Type()
	// Traversing structure fields
	// Specify the tagName value as the key in the map; the field value as the value in the map
	for i := 0; i < v.NumField(); i++ {
		fi := t.Field(i)
		log.Println("data:", fi.Name, " value", fi.Type)
		if tagValue := fi.Tag.Get(tagName); tagValue != "" {
			out[tagValue] = v.Field(i).Interface()
		}
	}

	return out
}
