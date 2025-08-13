package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/trace"
	"time"
)

// Демонстрация: как увидеть блокировку/разблокировку горутины на
// небуферизированном канале с помощью runtime/trace.
func main() {
	out := flag.String("out", "trace.out", "trace output file")
	flag.Parse()

	// Включаем запись трейса в файл. Затем его можно открыть через `go tool trace`.
	f, err := os.Create(*out)
	if err != nil { panic(err) }
	defer f.Close()
	if err := trace.Start(f); err != nil { panic(err) }
	defer trace.Stop()

	// Небуферизированный канал: отправитель блокируется, пока получатель не прочитает.
	ch := make(chan int)

	go func() {
		fmt.Println("sender: sending 1 (will block until recv)")
		ch <- 1 // здесь горутина заблокируется до чтения из канала
		fmt.Println("sender: sent 1 (unblocked)")
	}()

	// Даём отправителю время заблокироваться, чтобы в трейсе это было видно.
	time.Sleep(500 * time.Millisecond)
	fmt.Println("receiver: about to recv (will unblock sender)")
	v := <-ch // это чтение разблокирует отправителя
	fmt.Println("receiver: got", v)

	// Небольшая пауза, чтобы трейсер успел записать события.
	time.Sleep(200 * time.Millisecond)
}