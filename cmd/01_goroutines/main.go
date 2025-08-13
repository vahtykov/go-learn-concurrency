package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	delay := time.Duration(300) * time.Millisecond

	runtime.Gosched()

	time.Sleep(delay)
	fmt.Printf("worker %d done after %v\n", id, delay)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// При значении = 1, одновременно выполняется только одна горутина, последовательная работа
	runtime.GOMAXPROCS(1)
	fmt.Println("NumCPU:", runtime.NumCPU())

	var wg sync.WaitGroup
	start := time.Now()
	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}
	wg.Wait()
	fmt.Println("all workers done in", time.Since(start))
}
