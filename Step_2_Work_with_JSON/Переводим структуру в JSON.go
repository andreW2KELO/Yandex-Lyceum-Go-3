package main

import (
	"encoding/json"
	"fmt"
)

type Person2 struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	person := Person2{Name: "John", Age: 30}
	jsonBytes, err := json.Marshal(person)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(jsonBytes))
}
