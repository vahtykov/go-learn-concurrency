package main

import "fmt"

func main() {
	ch := make(chan string, 3)
	ch <- "A"
	ch <- "B"
	fmt.Println("sent A and B without blocking")

	// Неблокирующая попытка отправки в канал
	select {
	case ch <- "C":
		fmt.Println("sent C without blocking")
	default:
		fmt.Println("channel is full")
	}

	go func() {
		ch <- "D"
	}()

	fmt.Println("received", <-ch)
	fmt.Println("received", <-ch)
	
	select {
	case v := <-ch:
		fmt.Println("received", v)
	default:
		fmt.Println("channel is empty")
	}
}
