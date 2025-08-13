package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/trace"
	"time"
)

func main() {
	out := flag.String("out", "trace.out", "trace output file")
	flag.Parse()

	f, err := os.Create(*out)
	if err != nil { panic(err) }
	defer f.Close()
	if err := trace.Start(f); err != nil { panic(err) }
	defer trace.Stop()

	ch := make(chan int) // unbuffered

	go func() {
		fmt.Println("sender: sending 1 (will block until recv)")
		ch <- 1
		fmt.Println("sender: sent 1 (unblocked)")
	}()

	time.Sleep(500 * time.Millisecond) // даём отправителю успеть заблокироваться
	fmt.Println("receiver: about to recv (will unblock sender)")
	v := <-ch
	fmt.Println("receiver: got", v)

	time.Sleep(200 * time.Millisecond)
}