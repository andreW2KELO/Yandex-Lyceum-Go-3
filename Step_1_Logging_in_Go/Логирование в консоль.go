package main

import (
	"log"
	"os"
)

// По умолчанию пакет log выводит сообщения в стандартный поток вывода os.Stdout.
// В Go он представлен в виде переменной os.Stdout.

// Для вывода сообщений об ошибках, которые должны быть обработаны немедленно,
// используется стандартный поток ошибок os.Stderr.
// В Go для этого есть функция log.Print с префиксом [ERROR]:

func main() {
	log.SetOutput(os.Stderr)
	log.Println("[ERROR] Something went wrong!")
}
