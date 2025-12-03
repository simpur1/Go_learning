package main

import (
	"fmt"
	"time"
)

/*
==================== Select 基础语法 ====================

Select 是 Go 语言提供的多路复用机制，用于处理多个 channel 操作。

核心特性：
1. 同时等待多个 channel 操作
2. 哪个 case 先准备好就执行哪个
3. 多个 case 同时准备好时，随机选择一个
4. 有 default 分支时不会阻塞

本文件包含：
1. 基本 Select 语法
2. 多个 Channel 的处理
3. 随机选择演示
4. Default 分支的使用
5. 空 Select
6. Select 和 For 结合
7. 只接收不处理值
*/

func main() {
	fmt.Println("========== Go Select 基础 ==========\n")

	// 1. 基本 Select
	basicSelect()

	// 2. 多 Channel Select
	multiChannelSelect()

	// 3. 随机选择演示
	randomSelection()

	// 4. Default 分支
	defaultCase()

	// 5. 空 Select
	// emptySelect() // 会永久阻塞，取消注释可测试

	// 6. Select 和 For 循环
	selectWithLoop()

	// 7. 忽略接收值
	ignoreValue()
}

// ==================== 1. 基本 Select ====================
func basicSelect() {
	fmt.Println("========== 1. 基本 Select ==========")

	ch1 := make(chan string)
	ch2 := make(chan string)

	// goroutine 1: 1秒后发送
	go func() {
		time.Sleep(time.Second * 1)
		ch1 <- "来自 channel 1"
	}()

	// goroutine 2: 2秒后发送
	go func() {
		time.Sleep(time.Second * 2)
		ch2 <- "来自 channel 2"
	}()

	// Select 等待第一个准备好的 channel
	fmt.Println("等待 channel...")
	select {
	case msg1 := <-ch1:
		fmt.Printf("✓ 收到: %s\n", msg1)
	case msg2 := <-ch2:
		fmt.Printf("✓ 收到: %s\n", msg2)
	}

	fmt.Println("\n💡 说明:")
	fmt.Println("   - ch1 在 1 秒后准备好，所以先接收 ch1")
	fmt.Println("   - select 只执行一次，不会等待 ch2")
	fmt.Println("   - ch2 的数据会留在 channel 中（如果有缓冲）\n")
}

// ==================== 2. 多 Channel Select ====================
func multiChannelSelect() {
	fmt.Println("========== 2. 多 Channel Select ==========")

	ch1 := make(chan int, 2)
	ch2 := make(chan string, 2)
	ch3 := make(chan bool, 2)

	// 发送一些数据
	ch1 <- 100
	ch2 <- "hello"
	ch3 <- true

	// 接收 3 次
	for i := 0; i < 3; i++ {
		select {
		case num := <-ch1:
			fmt.Printf("  [%d] 从 ch1 收到: %d\n", i+1, num)
		case str := <-ch2:
			fmt.Printf("  [%d] 从 ch2 收到: %s\n", i+1, str)
		case flag := <-ch3:
			fmt.Printf("  [%d] 从 ch3 收到: %t\n", i+1, flag)
		default:
			fmt.Printf("  [%d] 所有 channel 都空了\n", i+1)
		}
	}

	fmt.Println("\n💡 说明:")
	fmt.Println("   - 可以同时监听多个不同类型的 channel")
	fmt.Println("   - 每次 select 只处理一个 case")
	fmt.Println("   - default 处理所有 channel 都阻塞的情况\n")
}

// ==================== 3. 随机选择演示 ====================
func randomSelection() {
	fmt.Println("========== 3. 随机选择演示 ==========")

	ch1 := make(chan string, 10)
	ch2 := make(chan string, 10)

	// 两个 channel 都提前发送数据（同时准备好）
	ch1 <- "A"
	ch2 <- "B"

	// 多次 select，观察随机性
	fmt.Println("多次 select，观察哪个 case 被选中：")
	for i := 0; i < 10; i++ {
		// 重新填充数据
		ch1 <- "A"
		ch2 <- "B"

		select {
		case <-ch1:
			fmt.Print("ch1 ")
		case <-ch2:
			fmt.Print("ch2 ")
		}
	}
	fmt.Println()

	fmt.Println("\n💡 说明:")
	fmt.Println("   - 当多个 case 同时准备好时")
	fmt.Println("   - Go 运行时会随机选择一个执行")
	fmt.Println("   - 这保证了公平性，避免饥饿")
	fmt.Println("   - 每次运行结果可能不同\n")
}

// ==================== 4. Default 分支 ====================
func defaultCase() {
	fmt.Println("========== 4. Default 分支 ==========")

	ch := make(chan int, 2)

	// 示例 1: channel 为空时的 default
	fmt.Println("示例 1: 非阻塞接收")
	select {
	case val := <-ch:
		fmt.Printf("  接收到: %d\n", val)
	default:
		fmt.Println("  ✗ channel 为空，立即返回（非阻塞）")
	}

	// 示例 2: channel 满时的 default
	fmt.Println("\n示例 2: 非阻塞发送")
	ch <- 1
	ch <- 2 // 填满缓冲区

	select {
	case ch <- 3:
		fmt.Println("  ✓ 发送成功")
	default:
		fmt.Println("  ✗ channel 已满，跳过发送（非阻塞）")
	}

	// 示例 3: 没有 default 会阻塞
	fmt.Println("\n示例 3: 有数据时正常接收")
	select {
	case val := <-ch:
		fmt.Printf("  ✓ 接收到: %d\n", val)
	default:
		fmt.Println("  default 不会执行")
	}

	fmt.Println("\n💡 说明:")
	fmt.Println("   - default 让 select 变成非阻塞")
	fmt.Println("   - 所有 case 都阻塞时执行 default")
	fmt.Println("   - 常用于轮询和跳过阻塞操作")
	fmt.Println("   - 注意: 过度使用会导致 CPU 空转\n")
}

// ==================== 5. 空 Select ====================
func emptySelect() {
	fmt.Println("========== 5. 空 Select ==========")
	fmt.Println("执行空 select...")

	select {}

	fmt.Println("这行永远不会执行")

	// 💡 说明:
	//   - select {} 会永久阻塞
	//   - 相当于无限等待
	//   - 用于阻止程序退出（少见）
	//   - 通常用在服务器主 goroutine
}

// ==================== 6. Select 和 For 循环 ====================
func selectWithLoop() {
	fmt.Println("========== 6. Select 和 For 循环 ==========")

	ch := make(chan int, 5)
	done := make(chan bool)

	// 生产者
	go func() {
		for i := 1; i <= 5; i++ {
			ch <- i
			time.Sleep(time.Millisecond * 300)
		}
		close(ch)
		done <- true
	}()

	// 消费者：使用 select 和 for
	fmt.Println("使用 select 接收数据:")
	count := 0
	for {
		select {
		case num, ok := <-ch:
			if !ok {
				fmt.Println("  channel 已关闭")
				goto END
			}
			count++
			fmt.Printf("  [%d] 接收: %d\n", count, num)
		case <-done:
			fmt.Println("  收到完成信号")
			goto END
		}
	}

END:
	fmt.Println("\n💡 说明:")
	fmt.Println("   - select 经常和 for 循环配合使用")
	fmt.Println("   - 需要检查 channel 是否关闭 (ok)")
	fmt.Println("   - 可以用 break/goto/return 退出循环")
	fmt.Println("   - 注意: break 只退出 select，不退出 for\n")
}

// ==================== 7. 忽略接收值 ====================
func ignoreValue() {
	fmt.Println("========== 7. 忽略接收值 ==========")

	ch1 := make(chan int, 1)
	ch2 := make(chan string, 1)
	done := make(chan struct{}, 1)

	ch1 <- 100
	ch2 <- "test"
	done <- struct{}{}

	// 只关心信号，不关心值
	select {
	case <-ch1:
		fmt.Println("  ch1 有数据（但我不需要值）")
	case <-ch2:
		fmt.Println("  ch2 有数据（但我不需要值）")
	case <-done:
		fmt.Println("  done 信号收到（空 struct）")
	}

	fmt.Println("\n💡 说明:")
	fmt.Println("   - 有时只需要知道 channel 是否有数据")
	fmt.Println("   - 可以直接 <-ch 不接收值")
	fmt.Println("   - done channel 常用 struct{} 类型（零内存）\n")
}

/*
==================== 核心要点总结 ====================

1. Select 语法结构：
   select {
   case <-ch1:
       // case 1
   case val := <-ch2:
       // case 2
   case ch3 <- value:
       // case 3（发送）
   default:
       // 非阻塞
   }

2. 执行规则：
   - 评估所有 case
   - 如果有 case 准备好，随机选一个执行
   - 如果都没准备好且有 default，执行 default
   - 如果都没准备好且无 default，阻塞

3. 随机选择：
   - 多个 case 同时准备好时随机选择
   - 保证公平性
   - 避免饥饿

4. Default 分支：
   - 使 select 变成非阻塞
   - 所有 case 阻塞时执行
   - 小心 CPU 空转

5. 常见组合：
   - select + for: 持续监听
   - select + timer: 超时控制
   - select + done: 优雅退出

==================== 最佳实践 ====================

✅ Do:
   - 用 select 处理多个 channel
   - 检查 channel 是否关闭 (val, ok := <-ch)
   - 用 default 实现非阻塞
   - 合理使用随机性

❌ Don't:
   - 不要在 select 外修改 case 涉及的 channel
   - 不要依赖 case 执行顺序
   - 不要过度使用 default（CPU 密集）
   - 不要忘记处理 channel 关闭

==================== 使用场景 ====================

✅ 何时使用 Select:
   - 需要同时等待多个 channel
   - 需要超时控制
   - 需要非阻塞操作
   - 需要优雅退出机制

✅ Select vs Range:
   - Range: 遍历单个 channel，直到关闭
   - Select: 监听多个 channel，灵活控制

==================== 下一步学习 ====================

掌握基础后，继续学习：
   → 02_select_timeout.go (超时控制)
   → 03_select_nonblocking.go (非阻塞操作)
   → 04_select_patterns.go (常用模式)
*/
