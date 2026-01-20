package main

import (
	"fmt"
	"runtime"
	"time"
)

func cpuIntensiveTask(id int) {
	fmt.Printf("CPU密集型任务 %d 开始\n", id)
	// 模拟CPU密集型计算
	sum := 0
	for i := 0; i < 100000000; i++ {
		sum += i
	}
	fmt.Printf("CPU密集型任务 %d 完成，结果: %d\n", id, sum)
}

func ioIntensiveTask(id int) {
	fmt.Printf("I/O密集型任务 %d 开始\n", id)
	// 模拟I/O操作
	time.Sleep(1 * time.Second)
	fmt.Printf("I/O密集型任务 %d 完成\n", id)
}

func main() {
	// 设置使用的CPU核心数
	runtime.GOMAXPROCS(2)

	fmt.Println("Go调度器演示：")
	fmt.Println("同时执行CPU密集型和I/O密集型任务")
	fmt.Println("----------------------------------")

	// 启动多个不同类型的任务
	go cpuIntensiveTask(1)
	go ioIntensiveTask(1)
	go cpuIntensiveTask(2)
	go ioIntensiveTask(2)

	// 等待所有任务完成
	time.Sleep(3 * time.Second)
	fmt.Println("\n所有任务执行完成")
}
