package main

import (
	"fmt"
	"net/http"
)

var counter = 0
var firstVal = 1
var secondVal = 1

func fibHandler(w http.ResponseWriter, r *http.Request) {
	switch counter {
	case 0:
		fmt.Fprint(w, "0")
	case 1:
		fmt.Fprint(w, "1")
	case 2:
		fmt.Fprint(w, "1")
	default:
		newVal := firstVal + secondVal
		fmt.Fprintf(w, "%d", newVal)
		firstVal = secondVal
		secondVal = newVal
	}

	counter++

}

func main() {
	http.HandleFunc("/", fibHandler)
	http.ListenAndServe(":8080", nil)
}
