package main

import (
	"fmt"
	"net/http"
	"regexp"
)

func Sanitize(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		match, err := regexp.Match("^[a-zA-Z]+$", []byte(name))
		if err != nil {
			fmt.Fprint(w, err)
		}
		if !match {
			fmt.Fprint(w, "hello dirty hacker")
			return
		}
		next(w, r)
	}
}

func SetDefaultName(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			q := r.URL.Query()
			q.Set("name", "stranger")

			r.URL.RawQuery = q.Encode()
		}
		next(w, r)
	}
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	fmt.Fprintf(w, "hello %s", name)
}

func main() {
	http.HandleFunc("/hello", SetDefaultName(Sanitize(HelloHandler)))
	http.ListenAndServe(":8080", nil)
}
