package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var (
	mu = sync.Mutex{}
)

func randomWait() int {
	workSeconds := rand.Intn(5 + 1)

	time.Sleep(time.Duration(workSeconds) * time.Second)

	return workSeconds
}

func main() {
	mainSeconds := time.Now()
	totalWorkSeconds := 0

	wg := sync.WaitGroup{}

	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			workSeconds := randomWait()
			mu.Lock()
			totalWorkSeconds += workSeconds
			mu.Unlock()
		}()

	}

	wg.Wait()

	fmt.Println("main:", time.Since(mainSeconds))
	fmt.Println("total:", totalWorkSeconds, "s")
}
