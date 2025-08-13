package main

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"time"
)

// Демонстрация утечки горутин:
// продьюсер бесконечно пытается отправить в канал и не имеет пути завершения.
func leakyGenerator() <-chan int {
	out := make(chan int)
	go func() {
		for {
			out <- 1 // заблокируется, если никто не читает
		}
	}()
	return out
}

// Исправленный продьюсер: умеет завершаться по контексту.
func fixedGenerator(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case out <- 1:
				// отправили
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	mode := flag.String("mode", "leak", "mode: leak or fix")
	flag.Parse()

	fmt.Println("NumGoroutine before:", runtime.NumGoroutine())

	switch *mode {
	case "leak":
		// Запускаем много «протекающих» продьюсеров и не читаем из них.
		for i := 0; i < 50; i++ {
			_ = leakyGenerator()
		}
		// Даём им время заблокироваться на отправке
		time.Sleep(300 * time.Millisecond)
		fmt.Println("NumGoroutine after leak start:", runtime.NumGoroutine())
		// В реальном сервисе такие горутины будут накапливаться.

	case "fix":
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		chs := make([]<-chan int, 0, 50)
		for i := 0; i < 50; i++ {
			chs = append(chs, fixedGenerator(ctx))
		}
		// Немного читаем, затем ждём завершения по контексту
		deadline := time.Now().Add(600 * time.Millisecond)
		count := 0
		for time.Now().Before(deadline) {
			for _, ch := range chs {
				select {
				case <-ch:
					count++
				default:
				}
			}
		}
		time.Sleep(200 * time.Millisecond)
		fmt.Println("received:", count)
		fmt.Println("NumGoroutine after fix:", runtime.NumGoroutine())
	default:
		fmt.Println("unknown mode")
	}
}
