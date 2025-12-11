package main

import (
	"fmt"
	"time"
)

func producer(ch chan<- string) {
	var msgs = []string{"data1", "data2", "data3", "data4", "data5"}

	for i := 0; i < len(msgs); i++ {
		ch <- msgs[i]
		fmt.Println("Produced:", msgs[i])
		time.Sleep(500 * time.Millisecond)
	}

	close(ch)
}

func consumer(ch <-chan string) {
	for msg := range ch {
		fmt.Println("Consumed:", msg)
		time.Sleep(800 * time.Millisecond)
	}
}

func main() {

	ch := make(chan string)

	go producer(ch)
	go consumer(ch)

	time.Sleep(3 * time.Second)
	fmt.Println("Main is done (but goroutines may still be running!)")
}
