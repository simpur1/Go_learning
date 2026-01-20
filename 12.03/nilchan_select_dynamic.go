package main

import (
	"fmt"
	"time"
)

func main() {
	var recvCh chan int = nil
	realCh := make(chan int, 0) // 无缓冲（示例）
	cmdCh := make(chan bool)    // true = 开启, false = 关闭

	// 生产者
	go func() {
		i := 0
		for {
			time.Sleep(500 * time.Millisecond)
			realCh <- i
			i++
		}
	}()

	// 控制器：发命令而不是直接写 recvCh
	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("\n>>> 发送命令：开启接收")
		cmdCh <- true

		time.Sleep(2 * time.Second)
		fmt.Println("\n>>> 发送命令：关闭接收")
		cmdCh <- false
	}()

	for {
		select {
		case on := <-cmdCh:
			if on {
				recvCh = realCh
			} else {
				recvCh = nil
			}
		case v := <-recvCh:
			fmt.Printf("收到数据：%d\n", v)
		default:
			time.Sleep(200 * time.Millisecond)
		}
	}
}
