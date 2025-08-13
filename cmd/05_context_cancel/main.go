package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				fmt.Println("worker 1: canceled:", ctx.Err())
				return
			case t := <-ticker.C:
				fmt.Println("worker 1: tick at", t.Format("15:04:05.000"))
			}
		}
	}()

	go func() {
		select {
		case <-ctx.Done():
			fmt.Println("worker 2: canceled:", ctx.Err())
			return
		case <-time.After(2 * time.Second):
			fmt.Println("worker 2: done")
			return
		}
	}()

	time.Sleep(2 * time.Second)
	// cancel()
	time.Sleep(200 * time.Millisecond)
	fmt.Println("main: done")
}
