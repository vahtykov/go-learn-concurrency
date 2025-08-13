package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	totalTasks := 10
	maxConcurrent := 3

	semaphore := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup

	for i := 1; i <= totalTasks; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			semaphore <- struct{}{} // acquire
			defer func() { <-semaphore }() // release

			d := time.Duration(200+rand.Intn(600)) * time.Millisecond
			time.Sleep(d)
			fmt.Printf("task %d took %v\n", id, d)
		}(i)
	}

	wg.Wait()
	fmt.Println("all tasks done")
}
