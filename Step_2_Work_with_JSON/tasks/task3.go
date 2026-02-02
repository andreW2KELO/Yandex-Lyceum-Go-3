package main

import (
	"bytes"
	"encoding/json"
	"io"
)

type Student struct {
	Name  string `json:"name"`
	Grade int    `json:"grade"`
}

func DecodeStudentFromReader(r io.Reader) (Student, error) {
	buf, err := io.ReadAll(r)
	if err != nil {
		return Student{}, err
	}
	decoder := json.NewDecoder(bytes.NewBuffer(buf))
	var student Student
	err = decoder.Decode(&student)
	return student, err
}
