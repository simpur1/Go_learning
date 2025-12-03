package main

import (
	"fmt"
	"time"
)

func main() {
	//控制信号
	quit := make(chan struct{})
	//模拟工作任务
	task := make(chan int)

	//启动worker
	go worker(task, quit)

	//发送几个任务
	task <- 1
	task <- 2

	//3秒后关闭worker
	time.Sleep(3 * time.Second)
	close(quit)

	time.Sleep(time.Second)
}

// 可控worker
func worker(task <-chan int, quit <-chan struct{}) {
	for {
		select {
		case t := <-task:
			fmt.Println("收到任务：", t)
		case <-quit:
			fmt.Println("收到退出信号，worker 停止")
			return
		case <-time.After(2*time.Second):
			fmt.Println("2秒没收到任务，自动退出")
			return
		}
	}
}
