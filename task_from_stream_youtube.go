package main

import (
	"sync"
)

// https://www.youtube.com/watch?v=v4EsDebU_es

func urlsMain() {
	urls := make([]string, 100000000)
	codes := make(map[int]int)
	workers := 5000

	mu := sync.Mutex{}
	wg := sync.WaitGroup{}

	ch := make(chan string)

	go func() {
		for _, url := range urls {
			ch <- url
		}
		close(ch)
	}()

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range ch {
				code := sendRequest(url)

				mu.Lock()
				codes[code]++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	//fmt.Println("codes:", codes)
}

func sendRequest(url string) (code int) {
	// какой то запрос ...
	return 200
}

func main() {
	urlsMain()
}
