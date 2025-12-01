package main

import (
	"fmt"
	"time"
)

func say(name string) {
	for i := 0; i < 5; i++ {
		fmt.Println(name, "=>", i)
		time.Sleep(200 * time.Millisecond)
	}
}
func main() {
	go say("goroutine-1")
	go say("goroutine-2")

	fmt.Println("main start")
	time.Sleep(2 * time.Second)
	fmt.Println("main end")
}

// func main() {
// 	fmt.Println("Hello World")
// }
