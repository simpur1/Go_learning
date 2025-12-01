package main

import (
	"fmt"
	"time"
)

/*
==================== Channel 基础完全指南 ====================

Channel 是 Go 中用于 goroutine 间通信的核心机制
核心理念："不要通过共享内存来通信，而要通过通信来共享内存"

本文件涵盖：
1. 无缓冲 Channel（同步）
2. 有缓冲 Channel（异步）
3. Channel 关闭
4. 遍历 Channel
5. 单向 Channel
6. nil Channel
7. Channel 的阻塞特性
*/

func main() {
	fmt.Println("========== Channel 基础学习 ==========\n")

	// 1. 无缓冲Channel
	unbufferedDemo()

	// 2. 有缓冲Channel
	bufferedDemo()

	// 3. Channel关闭
	closeDemo()

	// 4. 遍历Channel
	rangeDemo()

	// 5. 单向Channel
	directionalDemo()

	// 6. nil Channel
	nilChannelDemo()

	// 7. Channel阻塞特性
	blockingDemo()
}

// ==================== 1. 无缓冲Channel（同步通信）====================
func unbufferedDemo() {
	fmt.Println("========== 1. 无缓冲Channel ==========")

	// 创建无缓冲channel
	ch := make(chan int) // 或 make(chan int, 0)

	// 启动接收goroutine
	go func() {
		value := <-ch // 阻塞，直到有数据发送过来
		fmt.Printf("接收到: %d\n", value)
	}()

	// 主goroutine发送数据
	fmt.Println("准备发送数据...")
	ch <- 42 // 阻塞，直到有goroutine接收
	fmt.Println("数据发送完成")

	time.Sleep(time.Millisecond * 100) // 等待接收goroutine打印

	fmt.Println("\n✅ 无缓冲Channel特点：")
	fmt.Println("   - 发送和接收必须同时准备好")
	fmt.Println("   - 发送操作会阻塞，直到有接收者")
	fmt.Println("   - 接收操作会阻塞，直到有发送者")
	fmt.Println("   - 保证同步，数据必定被接收\n")
}

// ==================== 2. 有缓冲Channel（异步通信）====================
func bufferedDemo() {
	fmt.Println("========== 2. 有缓冲Channel ==========")

	// 创建容量为3的缓冲channel
	ch := make(chan string, 3)

	// 发送3个值（不会阻塞，因为缓冲区未满）
	ch <- "第一条消息"
	ch <- "第二条消息"
	ch <- "第三条消息"
	fmt.Println("已发送3条消息（未阻塞）")

	// 接收消息
	fmt.Println("接收:", <-ch)
	fmt.Println("接收:", <-ch)
	fmt.Println("接收:", <-ch)

	// 演示缓冲区满时的阻塞
	ch <- "A"
	ch <- "B"
	ch <- "C"
	// ch <- "D"  // ⚠️ 这会阻塞！因为缓冲区已满，没有接收者

	fmt.Printf("\n当前channel状态: len=%d, cap=%d\n", len(ch), cap(ch))

	fmt.Println("\n✅ 有缓冲Channel特点：")
	fmt.Println("   - 可以在没有接收者的情况下发送数据（缓冲区未满时）")
	fmt.Println("   - 缓冲区满时，发送操作阻塞")
	fmt.Println("   - 缓冲区空时，接收操作阻塞")
	fmt.Println("   - len(ch): 当前元素个数")
	fmt.Println("   - cap(ch): 缓冲区容量\n")

	// 清空channel
	<-ch
	<-ch
	<-ch
}

// ==================== 3. Channel关闭 ====================
func closeDemo() {
	fmt.Println("========== 3. Channel关闭 ==========")

	ch := make(chan int, 3)

	// 发送一些数据
	ch <- 1
	ch <- 2
	ch <- 3

	// 关闭channel
	close(ch)
	fmt.Println("Channel已关闭")

	// 关闭后仍可接收数据（从缓冲区）
	fmt.Println("接收:", <-ch) // 1
	fmt.Println("接收:", <-ch) // 2
	fmt.Println("接收:", <-ch) // 3

	// 从已关闭且为空的channel接收，会得到零值
	value := <-ch
	fmt.Printf("从已关闭的空channel接收: %d\n", value) // 0

	// 检查channel是否关闭
	value, ok := <-ch
	if !ok {
		fmt.Println("✓ Channel已关闭且为空")
	}
	fmt.Printf("value=%d, ok=%v\n", value, ok)

	fmt.Println("\n✅ Channel关闭规则：")
	fmt.Println("   - 只有发送者才能关闭channel")
	fmt.Println("   - 向已关闭的channel发送数据会panic")
	fmt.Println("   - 从已关闭的channel接收会得到零值和false")
	fmt.Println("   - 重复关闭channel会panic")
	fmt.Println("   - 关闭nil channel会panic\n")
}

// ==================== 4. 遍历Channel ====================
func rangeDemo() {
	fmt.Println("========== 4. 遍历Channel ==========")

	ch := make(chan int, 5)

	// 发送数据
	go func() {
		for i := 1; i <= 5; i++ {
			ch <- i
			time.Sleep(time.Millisecond * 100)
		}
		close(ch) // ⚠️ 必须关闭，否则range会永久阻塞
	}()

	// 用range遍历channel
	fmt.Println("遍历channel:")
	for value := range ch {
		fmt.Printf("  接收到: %d\n", value)
	}

	fmt.Println("\n✅ Range遍历特点：")
	fmt.Println("   - 自动接收channel中的所有值")
	fmt.Println("   - channel关闭时自动退出循环")
	fmt.Println("   - 如果channel未关闭，range会永久阻塞\n")
}

// ==================== 5. 单向Channel ====================
func directionalDemo() {
	fmt.Println("========== 5. 单向Channel ==========")

	// 双向channel
	ch := make(chan int, 2)

	// 只能发送的channel
	go sendOnly(ch)

	// 只能接收的channel
	receiveOnly(ch)

	fmt.Println("\n✅ 单向Channel特点：")
	fmt.Println("   - chan<- int: 只写channel")
	fmt.Println("   - <-chan int: 只读channel")
	fmt.Println("   - 双向channel可以转换为单向channel")
	fmt.Println("   - 单向channel不能转换为双向channel")
	fmt.Println("   - 用于函数参数，明确channel的使用方式\n")
}

// 只能发送的channel
func sendOnly(ch chan<- int) {
	fmt.Println("发送数据到只写channel...")
	ch <- 10
	ch <- 20
	close(ch)
	// value := <-ch  // ❌ 编译错误：不能从只写channel接收
}

// 只能接收的channel
func receiveOnly(ch <-chan int) {
	fmt.Println("从只读channel接收数据:")
	for value := range ch {
		fmt.Printf("  接收: %d\n", value)
	}
	// ch <- 30  // ❌ 编译错误：不能向只读channel发送
}

// ==================== 6. nil Channel ====================
func nilChannelDemo() {
	fmt.Println("========== 6. nil Channel ==========")

	var ch chan int // nil channel
	fmt.Printf("nil channel: %v\n", ch)

	// nil channel的行为
	fmt.Println("\n✅ nil Channel特点：")
	fmt.Println("   - 从nil channel接收：永久阻塞")
	fmt.Println("   - 向nil channel发送：永久阻塞")
	fmt.Println("   - 关闭nil channel：panic")
	fmt.Println("   - 在select中，nil channel的case永不执行")

	// 演示：select中nil channel的应用
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 1)

	ch1 <- 1
	ch2 <- 2

	for i := 0; i < 2; i++ {
		select {
		case val := <-ch1:
			fmt.Printf("\n从ch1接收: %d\n", val)
			ch1 = nil // 设置为nil，下次select不会选中这个case
		case val := <-ch2:
			fmt.Printf("从ch2接收: %d\n", val)
			ch2 = nil
		}
	}

	fmt.Println("✓ 通过设置为nil，可以在select中禁用某个channel\n")
}

// ==================== 7. Channel阻塞特性 ====================
func blockingDemo() {
	fmt.Println("========== 7. Channel阻塞特性 ==========")

	ch := make(chan int)

	// 情况1：发送阻塞
	go func() {
		fmt.Println("goroutine: 等待1秒后接收...")
		time.Sleep(time.Second)
		value := <-ch
		fmt.Printf("goroutine: 接收到 %d\n", value)
	}()

	fmt.Println("main: 准备发送（会阻塞，直到有接收者）...")
	ch <- 100
	fmt.Println("main: 发送完成")

	// 情况2：接收阻塞
	go func() {
		time.Sleep(time.Second)
		fmt.Println("goroutine: 发送数据...")
		ch <- 200
	}()

	fmt.Println("\nmain: 准备接收（会阻塞，直到有发送者）...")
	value := <-ch
	fmt.Printf("main: 接收到 %d\n", value)

	fmt.Println("\n✅ 阻塞总结：")
	fmt.Println("   无缓冲channel:")
	fmt.Println("     - 发送阻塞直到有接收者")
	fmt.Println("     - 接收阻塞直到有发送者")
	fmt.Println("   有缓冲channel:")
	fmt.Println("     - 发送阻塞当缓冲区满")
	fmt.Println("     - 接收阻塞当缓冲区空")
	fmt.Println("   nil channel:")
	fmt.Println("     - 发送和接收都永久阻塞\n")
}

/*
==================== 核心要点总结 ====================

1. Channel类型：
   - 无缓冲: make(chan T)     → 同步通信
   - 有缓冲: make(chan T, N)  → 异步通信

2. 基本操作：
   ch <- value    // 发送
   value := <-ch  // 接收
   close(ch)      // 关闭

3. Channel方向：
   chan<- T   // 只写
   <-chan T   // 只读
   chan T     // 双向

4. 重要规则：
   - 只有发送者关闭channel
   - 向已关闭channel发送会panic
   - 从已关闭channel接收会得到零值
   - 关闭已关闭channel会panic

5. 阻塞行为：
   - 无缓冲：发送和接收必须配对
   - 有缓冲：满时发送阻塞，空时接收阻塞
   - nil：永久阻塞

6. 最佳实践：
   - 谁创建谁关闭
   - 用defer确保关闭
   - range遍历前必须关闭
   - 使用单向channel明确意图

==================== 学习建议 ====================

✅ 已掌握基础？继续学习：
   → 02_channel_patterns.go (Select和超时)
   → 03_producer_consumer.go (生产者消费者)
   → 04_worker_pool.go (Worker Pool)

🎯 Channel是Go并发的精髓，务必多练习！
*/
