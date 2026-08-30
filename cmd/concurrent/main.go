package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Wi1low/go-practice/concurrent"
)

func main() {
	start := time.Now()

	pool := concurrent.NewWorkerPool(3)
	defer pool.Shundown()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	results := pool.Start(ctx)
	go func() {

		for i := 0; i < 20; i++ {
			task := concurrent.NewSquareTask(i, i+1)
			pool.Submit(task)
		}
		pool.Shundown()
	}()

	resultsCount, errorsCount := 0, 0

	for result := range results {
		if result.Err != nil {
			errorsCount++
		}
		resultsCount++
		fmt.Printf("Result ID=%d Output=%v Duration=%v Err=%v\n", result.ID, result.Output, result.Duration, result.Err)
	}

	fmt.Printf("Total %d results, %d errors\n", resultsCount, errorsCount)
	fmt.Printf("Elapsed: %v\n", time.Since(start))
}
