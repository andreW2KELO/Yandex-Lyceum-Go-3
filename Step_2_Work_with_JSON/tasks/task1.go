package main

import (
	"encoding/json"
	"fmt"
)

func SerializeIntSlice(nums []int) ([]byte, error) {
	b, err := json.Marshal(nums)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func main() {
	b, err := SerializeIntSlice([]int{1, 2, 3})
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(string(b))
	}
}
