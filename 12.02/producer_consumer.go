package main

import "fmt"

func producer(out chan<- int) {
	for i := 0; i < 5; i++ {
		out <- i
	}
	close(out)
}

func consumer(in <-chan int) {
	for v := range in {
		fmt.Println("接收：", v)
	}
}

func main() {
	ch := make(chan int)

	go producer(ch)
	consumer(ch)
}
