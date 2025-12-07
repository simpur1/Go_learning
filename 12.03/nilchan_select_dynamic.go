package main

import (
	"fmt"
	"time"
)

func main() {
	//1,初始化变量：控制开关通道 + 实际数据通道
	var recvCh chan int = nil //初始禁用(nil)
	realCh := make(chan int)  //无缓冲数据通道(也可设为缓冲：make(chan int, 2))

	fmt.Println("=== 程序启动 ===")
	fmt.Printf("初始状态：recvCh=%v（nil=禁用），realCh=%v（非nil=就绪）\n", recvCh, realCh)

	//启动数据生产者：每500ms 往realCh发送一个数字
	go func() {
		i := 0
		for {
			time.Sleep(500 * time.Millisecond)
			realCh <- i
			i++
		}
	}()

	//控制器：几秒后开启接收、几秒后再关闭接收
	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("\n>>> 将 recvCh = realCh ，开启接收数据")
		recvCh = realCh

		time.Sleep(2 * time.Second)
		fmt.Println("\n>>> 将recvCh = nil，再次禁用接收")
		recvCh = nil
	}()

	//主 goroutine 使用select 控制行为
	for {
		select {
		case v := <-recvCh:
			//当recvCh 为nil时，这个case不会触发，也不会阻塞
			fmt.Printf("收到数据：%d\n", v)
		default:
			//当recvCh为nil或没有数据时，执行default
			time.Sleep(200 * time.Millisecond)
		}
	}
}
