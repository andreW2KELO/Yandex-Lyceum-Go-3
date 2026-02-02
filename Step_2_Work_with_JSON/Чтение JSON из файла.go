package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Создаём структуру для хранения данных из JSON-файла
type Person3 struct {
	Name  string `json:"name"`  // Поле Name для хранения имени
	Email string `json:"email"` // Поле Email для хранения адреса электронной почты
}

func main() {
	file, err := os.Open("Step_2_Work_with_JSON/data.json") // Открываем файл "data.json"
	if err != nil {
		fmt.Println("Ошибка при открытии файла:", err)
		return
	}
	defer file.Close()

	byteValue, _ := io.ReadAll(file) // Считываем содержимое файла

	var persons []Person3                     // Создаём переменную для хранения данных из JSON
	err = json.Unmarshal(byteValue, &persons) // Декодируем JSON в структуру Person
	if err != nil {
		fmt.Println("Ошибка при декодировании JSON:", err)
		return
	}

	for _, person := range persons {
		fmt.Println("Имя:", person.Name)         // Выводим имя из структуры Person
		fmt.Println("Email:", person.Email+"\n") // Выводим адрес электронной почты из структуры Person
	}
}
