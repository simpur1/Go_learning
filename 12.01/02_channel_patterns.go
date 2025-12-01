package main

import (
	"fmt"
	"time"
)

/*
==================== Channel 常用模式 ====================

本文件涵盖：
1. Select 多路复用
2. 超时控制（Timeout）
3. 非阻塞操作
4. 定时器（Ticker）
5. 退出信号（Done Channel）
6. Or-Done 模式
*/

func main() {
	fmt.Println("========== Channel 常用模式 ==========\n")

	// 1. Select基础
	selectBasic()

	// 2. 超时控制
	timeoutPattern()

	// 3. 非阻塞操作
	nonBlockingPattern()

	// 4. 定时器
	tickerPattern()

	// 5. 退出信号
	donePattern()

	// 6. Or-Done模式
	orDonePattern()
}

// ==================== 1. Select 多路复用 ====================
func selectBasic() {
	fmt.Println("========== 1. Select 基础 ==========")

	ch1 := make(chan string)
	ch2 := make(chan string)

	// goroutine 1
	go func() {
		time.Sleep(time.Second * 1)
		ch1 <- "来自channel 1"
	}()

	// goroutine 2
	go func() {
		time.Sleep(time.Second * 2)
		ch2 <- "来自channel 2"
	}()

	// select 等待多个channel
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("收到:", msg1)
		case msg2 := <-ch2:
			fmt.Println("收到:", msg2)
		}
	}

	fmt.Println("\n✅ Select特点：")
	fmt.Println("   - 同时等待多个channel操作")
	fmt.Println("   - 哪个case先准备好就执行哪个")
	fmt.Println("   - 多个case同时准备好，随机选择一个")
	fmt.Println("   - 所有case都阻塞时，执行default（如果有）\n")
}

// ==================== 2. 超时控制 ====================
func timeoutPattern() {
	fmt.Println("========== 2. 超时控制 ==========")

	ch := make(chan string)

	// 模拟慢操作
	go func() {
		time.Sleep(time.Second * 2)
		ch <- "操作完成"
	}()

	// 方法1: 使用time.After
	fmt.Println("方法1: time.After")
	select {
	case res := <-ch:
		fmt.Println("  成功:", res)
	case <-time.After(time.Second * 1):
		fmt.Println("  ⏰ 超时！操作耗时过长")
	}

	// 方法2: 使用context（更推荐）
	fmt.Println("\n方法2: time.NewTimer (可以手动停止)")
	ch2 := make(chan string)
	go func() {
		time.Sleep(time.Millisecond * 500)
		ch2 <- "快速操作"
	}()

	timer := time.NewTimer(time.Second * 2)
	defer timer.Stop() // 及时停止timer，释放资源

	select {
	case res := <-ch2:
		fmt.Println("  成功:", res)
	case <-timer.C:
		fmt.Println("  ⏰ 超时")
	}

	fmt.Println("\n✅ 超时模式最佳实践：")
	fmt.Println("   - 使用time.After适合一次性超时")
	fmt.Println("   - 使用time.NewTimer适合需要取消的场景")
	fmt.Println("   - 用defer timer.Stop()释放资源")
	fmt.Println("   - 生产环境建议使用context.WithTimeout\n")
}

// ==================== 3. 非阻塞操作 ====================
func nonBlockingPattern() {
	fmt.Println("========== 3. 非阻塞操作 ==========")

	messages := make(chan string, 2)
	signals := make(chan bool)

	// 非阻塞发送
	fmt.Println("非阻塞发送:")
	select {
	case messages <- "消息1":
		fmt.Println("  ✓ 发送成功: 消息1")
	default:
		fmt.Println("  ✗ 发送失败: channel已满")
	}

	messages <- "消息2"
	messages <- "消息3"

	select {
	case messages <- "消息4":
		fmt.Println("  ✓ 发送成功: 消息4")
	default:
		fmt.Println("  ✗ 发送失败: channel已满（容量=2）")
	}

	// 非阻塞接收
	fmt.Println("\n非阻塞接收:")
	select {
	case msg := <-messages:
		fmt.Println("  ✓ 接收成功:", msg)
	default:
		fmt.Println("  ✗ 接收失败: channel为空")
	}

	// 从空channel非阻塞接收
	select {
	case msg := <-signals:
		fmt.Println("  ✓ 接收成功:", msg)
	default:
		fmt.Println("  ✗ 接收失败: channel为空")
	}

	fmt.Println("\n✅ 非阻塞模式：")
	fmt.Println("   - 使用select + default实现")
	fmt.Println("   - 不会阻塞程序执行")
	fmt.Println("   - 适合轮询场景")
	fmt.Println("   - 避免goroutine泄漏\n")
}

// ==================== 4. 定时器模式 ====================
func tickerPattern() {
	fmt.Println("========== 4. 定时器（Ticker）==========")

	// 创建定时器，每500ms触发一次
	ticker := time.NewTicker(time.Millisecond * 500)
	defer ticker.Stop() // 必须停止，避免资源泄漏

	// 超时控制
	timeout := time.After(time.Second * 2)

	count := 0
	fmt.Println("定时器开始（每500ms打印一次）:")

	for {
		select {
		case t := <-ticker.C:
			count++
			fmt.Printf("  [%d] Tick at %v\n", count, t.Format("15:04:05.000"))
		case <-timeout:
			fmt.Println("\n⏰ 超时，停止定时器")
			return
		}
	}

	// 注: 如果没有timeout，这个循环会一直执行
}

// ==================== 5. 退出信号模式 ====================
func donePattern() {
	fmt.Println("\n========== 5. 退出信号（Done Channel）==========")

	// done channel用于通知goroutine退出
	done := make(chan bool)

	// 工作goroutine
	go func() {
		fmt.Println("工作goroutine启动...")
		for {
			select {
			case <-done:
				fmt.Println("  收到退出信号，清理资源...")
				fmt.Println("  工作goroutine退出")
				return
			default:
				fmt.Println("  工作中...")
				time.Sleep(time.Millisecond * 500)
			}
		}
	}()

	// 让它工作一会儿
	time.Sleep(time.Second * 2)

	// 发送退出信号
	fmt.Println("\n主goroutine发送退出信号")
	done <- true

	time.Sleep(time.Millisecond * 100) // 等待清理完成

	fmt.Println("\n✅ Done Channel模式：")
	fmt.Println("   - 用空struct{}更省内存: make(chan struct{})")
	fmt.Println("   - 关闭channel通知多个goroutine: close(done)")
	fmt.Println("   - 通常结合select使用")
	fmt.Println("   - Context包是done模式的升级版\n")
}

// ==================== 6. Or-Done 模式 ====================
func orDonePattern() {
	fmt.Println("========== 6. Or-Done 模式 ==========")

	// 创建一个慢channel
	slowCh := make(chan int)
	go func() {
		for i := 1; i <= 5; i++ {
			time.Sleep(time.Millisecond * 500)
			slowCh <- i
		}
		close(slowCh)
	}()

	// done信号
	done := make(chan struct{})

	// 2秒后发送done信号
	go func() {
		time.Sleep(time.Second * 2)
		close(done)
	}()

	// orDone包装：任一channel关闭就停止
	fmt.Println("开始接收（2秒后强制停止）:")
	for val := range orDone(done, slowCh) {
		fmt.Printf("  接收: %d\n", val)
	}

	fmt.Println("\n✓ 已提前退出（done信号触发）")

	fmt.Println("\n✅ Or-Done模式：")
	fmt.Println("   - 组合done信号和数据channel")
	fmt.Println("   - 任一channel关闭就停止")
	fmt.Println("   - 避免goroutine泄漏")
	fmt.Println("   - 常用于pipeline模式\n")
}

// orDone辅助函数：当done关闭或ch关闭时停止
func orDone(done <-chan struct{}, ch <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case v, ok := <-ch:
				if !ok {
					return
				}
				select {
				case out <- v:
				case <-done:
					return
				}
			}
		}
	}()
	return out
}

/*
==================== 核心模式总结 ====================

1. Select多路复用：
   select {
   case <-ch1:
       // 处理ch1
   case <-ch2:
       // 处理ch2
   default:
       // 非阻塞
   }

2. 超时控制：
   select {
   case res := <-ch:
       // 成功
   case <-time.After(timeout):
       // 超时
   }

3. 非阻塞：
   select {
   case ch <- value:
       // 发送成功
   default:
       // channel满，跳过
   }

4. 定时器：
   ticker := time.NewTicker(interval)
   defer ticker.Stop()
   for t := range ticker.C {
       // 定时任务
   }

5. 退出信号：
   done := make(chan struct{})
   select {
   case <-done:
       return
   default:
       // 继续工作
   }

6. Or-Done：
   - 组合done和数据channel
   - 优雅退出机制

==================== 最佳实践 ====================

✅ Do:
   - 使用select处理多个channel
   - 用time.After实现超时
   - 用default实现非阻塞
   - 用defer停止ticker
   - 用close(done)通知多个goroutine

❌ Don't:
   - 忘记停止ticker（资源泄漏）
   - 过度使用default（CPU密集）
   - 在select中使用time.After循环（内存泄漏）
   - 忘记处理done信号

==================== 下一步学习 ====================

掌握这些模式后，可以学习：
   → 03_producer_consumer.go (生产者-消费者)
   → 04_worker_pool.go (Worker Pool)
   → 05_pipeline.go (Pipeline流水线)
*/
