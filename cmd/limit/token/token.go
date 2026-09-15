package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/Wi1low/go-practice/algo/limit"
)

func main() {
	tb := limit.NewToken(time.Second, 1, 50)
	var wg sync.WaitGroup

	// go tb.tiktik()
	fmt.Println("tb len: ", tb.Len())
	worker := 50
	wg.Add(worker)
	for i := range worker {
		go func(i int) {
			defer wg.Done()
			// if i == 20 {
			// 	tb.Close()
			// }
			for {
				if tb.Allow() {
					fmt.Printf("[goroutine %d] got a token\n", i)
				} else {
					fmt.Printf("[goroutine %d] exit\n", i)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}
