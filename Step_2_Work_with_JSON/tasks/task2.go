package main

import "encoding/json"

func DeserializeStringMap(data string) (map[string]string, error) {
	var m map[string]string
	err := json.Unmarshal([]byte(data), &m)
	if err != nil {
		return nil, err
	}
	return m, err
}

func main() {

}
