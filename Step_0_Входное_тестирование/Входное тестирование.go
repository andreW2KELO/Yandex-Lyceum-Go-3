package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func doSomething(val int) int {
	return val * val
}

// job представляет задание для worker-а.
type job struct {
	index int
	value int
}

// result представляет результат выполнения задания.
type result struct {
	index int
	value int
}

func ParallelMapCtx(ctx context.Context, inputs []int, fn func(int) int, workers int) ([]int, error) {
	n := len(inputs)

	// 1. Каналы для заданий и результатов.
	jobs := make(chan job, n)
	results := make(chan result, n)
	errs := make(chan error, 1)

	var wg sync.WaitGroup

	// 2. Запуск пула горутин (Worker Pool).
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					errs <- ctx.Err()
					return
				case j, ok := <-jobs:
					if !ok {
						return
					}
					output := fn(j.value)
					select {
					case results <- result{index: j.index, value: output}:
					case <-ctx.Done():
						errs <- ctx.Err()
						return
					}

				}
			}
		}()
	}

	// 3. Отправка заданий
	go func() {
		defer close(jobs)
		for i, val := range inputs {
			select {
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			case jobs <- job{index: i, value: val}:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	output := make([]int, n)

	for {
		select {
		case err := <-errs:
			if err != nil {
				return nil, err
			}
		case r, ok := <-results:
			if !ok {
				return output, nil
			}
			output[r.index] = r.value

		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()
	res, err := ParallelMapCtx(ctx, []int{3, 4, 5, 6, 7, 8, 9}, doSomething, 2)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(res)
}
