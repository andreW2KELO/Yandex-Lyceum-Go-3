package main

import (
	"fmt"
	"net/http"
)

// http.Handler и http.HandleFunc — это два способа обработки HTTP-запросов в Go.
// http.Handler — интерфейс, который определяет метод ServeHTTP и с его помощью принимает
// http.ResponseWriter и *http.Request. Объект, который реализует этот интерфейс,
// можно использовать для обработки HTTP-запросов.
// Например, http.FileServer реализует http.Handler,
// а эта функция обслуживает статические файлы из указанной директории.

// Пример с http.Handler:
type MyHandler struct{}

func (h *MyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello, World!")
}

func main() {
	handler := &MyHandler{}
	http.ListenAndServe(":8080", handler)
}
