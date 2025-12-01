package main

import (
	"fmt"
)

func worker(id int, done chan bool) {
	fmt.Println("worker", id, "start")
	//假装干点活
	for i := 0; i < 3; i++ {
		fmt.Println("worker", id, "step", i)
	}
	fmt.Println("worker", id, "done")
	done <- true //告诉外面：我干完了
}

func main() {
	done := make(chan bool, 2) //带缓冲的channel，容量为2

	go worker(1, done)
	go worker(2, done)

	<-done //等第一个worker完成
	<-done //等第二个worker完成

	fmt.Println("all workers done")
}
