package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

var storage = NewStore()

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Store struct {
	mu     sync.Mutex
	users  map[int]User
	nextID int
}

func NewStore() *Store {
	return &Store{
		users:  make(map[int]User),
		nextID: 1,
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func loggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(rec, r)

			duration := float64(time.Since(start).Microseconds()) / 1000.0
			// тест ожидает формат вроде: INFO POST /users 200 0.050ms
			logger.Info(
				"", // msg оставляем пустым, чтобы slog не добавлял msg=
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", duration,
			)
		})
	}
}

func (s *Store) CreateUser(name string, age int) User {
	s.mu.Lock()
	defer s.mu.Unlock()
	user := User{
		ID:   s.nextID,
		Name: name,
		Age:  age,
	}
	s.users[s.nextID] = user
	s.nextID++
	return user
}

func (s *Store) GetUser(id int) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	return u, ok
}

func postUserHandler(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user := storage.CreateUser(data.Name, data.Age)
	json.NewEncoder(w).Encode(user)
}

func getUserHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/users/")
	if path == "" || strings.Contains(path, "/") {
		http.NotFound(w, r)
		return
	}

	id, err := strconv.Atoi(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	user, ok := storage.GetUser(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	json.NewEncoder(w).Encode(user)
}

func main() {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	mux := http.NewServeMux()
	mux.HandleFunc("/users", postUserHandler)
	mux.HandleFunc("/users/", getUserHandler)

	// Оборачиваем mux в middleware с логгером
	handler := loggingMiddleware(logger)(mux)

	http.ListenAndServe(":8080", handler)
}
