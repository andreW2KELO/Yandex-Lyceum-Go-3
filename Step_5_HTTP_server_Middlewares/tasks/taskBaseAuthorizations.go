package main

import (
	"fmt"
	"net/http"
)

func Authorization(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()
		fmt.Printf("username: %s\npassword: %s\nok: %t\n", username, password, ok)
		if !ok || username == "" || password == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func answerHandler(w http.ResponseWriter, r *http.Request) {
	username, _, _ := r.BasicAuth()
	fmt.Fprintf(w, "Welcome, %s!", username)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/answer", Authorization(answerHandler))
	http.ListenAndServe(":8080", mux)
}
