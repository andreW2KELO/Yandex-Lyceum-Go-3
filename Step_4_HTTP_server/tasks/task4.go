package main

import (
	"fmt"
	"net/http"
)

func echoHandler2(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("msg")
	if text == "" {
		fmt.Fprintf(w, "empty")
		return
	}
	fmt.Fprintf(w, text)
}

func main() {
	http.HandleFunc("/echo", echoHandler2)
	http.ListenAndServe(":8080", nil)
}
