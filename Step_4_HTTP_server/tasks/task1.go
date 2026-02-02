package main

import (
	"fmt"
	"net/http"
	"unicode"
)

func handler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		fmt.Fprint(w, "hello stranger")
		return
	}
	for _, symb := range name {
		if !unicode.IsLetter(symb) || symb > unicode.MaxASCII {
			fmt.Fprint(w, "hello dirty hacker")
			return
		}
	}
	fmt.Fprint(w, "hello ", name)
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
