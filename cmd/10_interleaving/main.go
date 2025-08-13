package main

import (
	"fmt"
	"runtime"
	"sync"
)

func busy(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < 5; i++ {
		fmt.Printf("g%d step %d\n", id, i)
		for j := 0; j < 5_000_000; j++ {
		}
		// включи строку ниже и сравни
		// runtime.Gosched()
	}
}

func main() {
	runtime.GOMAXPROCS(1)

	var wg sync.WaitGroup

	wg.Add(1)
	go busy(1, &wg)

	wg.Add(1)
	busy(2, &wg)

	wg.Wait()
}
