package main

import (
	"flag"
	"fmt"
	"math/rand"
	"time"
)

type counters struct {
	produced int
	consumed int
	dropped  int
}

// Наивный вариант: маленький буфер, продьюсер быстрее — он блокируется на send.
func naive() {
	jobs := make(chan int, 8) // small buffer
	var c counters

	// producer faster than consumer
	go func() {
		for i := 0; i < 200; i++ {
			jobs <- i // blocks when buffer is full
			c.produced++
			time.Sleep(2 * time.Millisecond)
		}
		close(jobs)
	}()

	for j := range jobs {
		_ = work(j)
		c.consumed++
	}
	fmt.Printf("naive: produced=%d consumed=%d dropped=%d\n", c.produced, c.consumed, c.dropped)
}

// Стратегия drop: при полном канале не ждём — отбрасываем запись.
func drop() {
	jobs := make(chan int, 8)
	var c counters

	go func() {
		for i := 0; i < 200; i++ {
			select {
			case jobs <- i:
				c.produced++
			default:
				c.dropped++ // drop when full
			}
			time.Sleep(2 * time.Millisecond)
		}
		close(jobs)
	}()

	for j := range jobs {
		_ = work(j)
		c.consumed++
	}
	fmt.Printf("drop: produced=%d consumed=%d dropped=%d\n", c.produced, c.consumed, c.dropped)
}

// Стратегия timeout: ждём ограниченное время, дальше считаем как drop.
func timeoutSend() {
	jobs := make(chan int, 8)
	var c counters

	go func() {
		for i := 0; i < 200; i++ {
			select {
			case jobs <- i:
				c.produced++
			case <-time.After(3 * time.Millisecond):
				c.dropped++ // treat as timeout/drop
			}
		}
		close(jobs)
	}()

	for j := range jobs {
		_ = work(j)
		c.consumed++
	}
	fmt.Printf("timeout: produced=%d consumed=%d dropped=%d\n", c.produced, c.consumed, c.dropped)
}

// Ограничение параллелизма продьюсеров через семафор (буферизированный канал).
func semaphore() {
	jobs := make(chan int, 32)
	var c counters
	sem := make(chan struct{}, 8) // allow up to 8 producers concurrently

	go func() {
		for i := 0; i < 200; i++ {
			sem <- struct{}{}
			go func(v int) {
				defer func() { <-sem }()
				select {
				case jobs <- v:
					// produced
					rndSleep(1, 3)
					c.produced++
				case <-time.After(4 * time.Millisecond):
					c.dropped++
				}
			}(i)
		}
		// wait for producers to finish
		for i := 0; i < cap(sem); i++ { sem <- struct{}{} }
		close(jobs)
	}()

	for j := range jobs {
		_ = work(j)
		c.consumed++
	}
	fmt.Printf("semaphore: produced=%d consumed=%d dropped=%d\n", c.produced, c.consumed, c.dropped)
}

// Медленный консьюмер — имитируем нагрузку, чтобы создать давление на очередь.
func work(j int) int {
	rndSleep(4, 7)
	return j * j
}

func rndSleep(minMs, maxMs int) {
	d := time.Duration(minMs+rand.Intn(maxMs-minMs+1)) * time.Millisecond
	time.Sleep(d)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	mode := flag.String("mode", "naive", "naive | drop | timeout | semaphore")
	flag.Parse()

	switch *mode {
	case "naive":
		naive()
	case "drop":
		drop()
	case "timeout":
		timeoutSend()
	case "semaphore":
		semaphore()
	default:
		fmt.Println("unknown mode")
	}
}


