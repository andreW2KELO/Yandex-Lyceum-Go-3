package main

import (
	"fmt"
	"net/http"
	"sync"
)

var (
	mu       sync.Mutex
	prev     = 0
	curr     = 1
	requests = 0
)

func Metrics(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			mu.Lock()
			defer mu.Unlock()
			requests++
		}
		next(w, r)
	}
}

func fibHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	switch requests {
	case 0:
		fmt.Fprint(w, "0")
	case 1:
		fmt.Fprint(w, "1")
	case 2:
		fmt.Fprint(w, "1")
	default:
		newVal := prev + curr
		fmt.Fprintf(w, "%d", newVal)
		prev = curr
		curr = newVal
	}
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	fmt.Fprintf(w, "rpc_duration_milliseconds_count %d", requests)
}

func main() {
	http.HandleFunc("/", Metrics(fibHandler))
	http.HandleFunc("/metrics", metricsHandler)
	http.ListenAndServe(":8080", nil)
}
