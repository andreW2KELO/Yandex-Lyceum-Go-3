package main

import (
	"encoding/json"
	"fmt"
)

// Твой тип
type NullString struct {
	String string
	Valid  bool
}

// Кастомная логика распаковки JSON
func (ns *NullString) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		ns.Valid = false
		return nil
	}
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	ns.String = str
	ns.Valid = true
	return nil
}

// Пример структуры, где используется NullString
type User struct {
	Name  string     `json:"name"`
	Email NullString `json:"email"`
}

func main() {
	// Пример 1 — email присутствует
	jsonData1 := `{"name": "Анна", "email": "anna@example.com"}`
	// Пример 2 — email равен null
	jsonData2 := `{"name": "Иван", "email": null}`

	var u1, u2 User

	// Распаковка первого
	if err := json.Unmarshal([]byte(jsonData1), &u1); err != nil {
		panic(err)
	}
	fmt.Printf("u1: %+v\n", u1)
	// Распаковка второго
	if err := json.Unmarshal([]byte(jsonData2), &u2); err != nil {
		panic(err)
	}
	fmt.Printf("u2: %+v\n", u2)

	// Проверим как можно использовать Valid
	if u2.Email.Valid {
		fmt.Println("Email:", u2.Email.String)
	} else {
		fmt.Println("Email отсутствует")
	}
}
