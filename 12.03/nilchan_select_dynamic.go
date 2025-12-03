package main

import (
	"fmt"
	"time"
)

func main() {
	//1,初始化变量：控制开关通道 + 实际数据通道
	var recvCh chan int = nil  //初始禁用(nil)
	realCh := make(chan int)  //无缓冲数据通道(也可设为缓冲：make(chan int, 2))

	fmt.Println("=== 程序启动 ===")
	fmt.Printf("初始状态：recvCh=%v（nil=禁用），realCh=%v（非nil=就绪）\n", recvCh, realCh)
}