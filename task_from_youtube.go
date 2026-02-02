package main

import (
	"fmt"
	"sync"
)

// https://www.youtube.com/watch?v=U3fEaBDZvyE
// last task

func main() {
	ch1 := make(chan int, 10)
	ch2 := make(chan int, 10)

	ch1 <- 1
	ch2 <- 2
	ch2 <- 4
	close(ch1)
	close(ch2)

	ch3 := merge[int](ch1, ch2)

	for val := range ch3 {
		fmt.Println(val)
	}
}

func merge[T any](channels ...chan T) chan T {
	result := make(chan T)

	wg := sync.WaitGroup{}
	wg.Add(len(channels))

	for _, ch := range channels {
		ch := ch
		go func() {
			defer wg.Done()

			for v := range ch {
				result <- v
			}
		}()
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	return result
}
