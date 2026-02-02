package main

import (
	"encoding/json"
	"io"
)

func EncodeStudentsToWriter(w io.Writer, students []Student) error {
	encoder := json.NewEncoder(w)
	err := encoder.Encode(students)
	if err != nil {
		return err
	}
	return nil
}
