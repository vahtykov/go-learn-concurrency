package main

import (
	"fmt"
	"sync"
)

func main() {
	inputs := []int{1, 2, 3, 4, 5, 6}

	in := make(chan int)
	go func() {
		defer close(in)
		for _, v := range inputs {
			in <- v
		}
	}()

	workers := 3
	out := make(chan int)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int, in <-chan int, out chan<- int) {
			defer wg.Done()
			for v := range in {
				out <- v * 2
			}
		}(i, in, out)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	var results []int
	for v := range out {
		results = append(results, v)
	}
	fmt.Println("results:", results)
}
