package main

import (
	"fmt"
	"time"
)

/*
==================== Select 常用模式 ====================

这是实战中最常用的 Select 模式合集。

本文件包含：
1. 定时器模式（Ticker）
2. 心跳检测
3. 优雅退出
4. 多路监听
5. 优先级选择
6. Fan-in 模式（多源合并）
*/

func main() {
	fmt.Println("========== Select 常用模式 ==========\n")

	// 1. 定时器模式
	tickerPattern()

	// 2. 心跳检测
	heartbeatPattern()

	// 3. 优雅退出
	gracefulShutdown()

	// 4. 多路监听
	multiplexing()

	// 5. 优先级选择
	prioritySelect()

	// 6. Fan-in 模式
	fanInPattern()
}

// ==================== 1. 定时器模式 ====================
func tickerPattern() {
	fmt.Println("========== 1. 定时器模式（Ticker）==========")

	ticker := time.NewTicker(time.Millisecond * 500)
	defer ticker.Stop()

	timeout := time.After(time.Second * 3)
	count := 0

	fmt.Println("每500ms执行一次任务：")

	for {
		select {
		case t := <-ticker.C:
			count++
			fmt.Printf("  [%d] 执行定时任务 at %s\n", count, t.Format("15:04:05.000"))

		case <-timeout:
			fmt.Println("\n⏰ 超时，停止定时器")
			return
		}
	}
}

// ==================== 2. 心跳检测 ====================
func heartbeatPattern() {
	fmt.Println("\n========== 2. 心跳检测 ==========")

	heartbeat := time.NewTicker(time.Second * 1)
	defer heartbeat.Stop()

	dataStream := make(chan string)
	timeout := time.After(time.Second * 5)

	// 模拟数据源
	go func() {
		for i := 1; i <= 3; i++ {
			time.Sleep(time.Millisecond * 800)
			dataStream <- fmt.Sprintf("数据 %d", i)
		}
		// 之后不再发送数据，但心跳会继续
	}()

	fmt.Println("监听数据流和心跳：")

	for {
		select {
		case data := <-dataStream:
			fmt.Printf("  📦 收到数据: %s\n", data)

		case <-heartbeat.C:
			fmt.Println("  💓 心跳")

		case <-timeout:
			fmt.Println("\n⏰ 监听超时，退出")
			return
		}
	}
}

// ==================== 3. 优雅退出 ====================
func gracefulShutdown() {
	fmt.Println("\n========== 3. 优雅退出 ==========")

	jobs := make(chan int, 5)
	done := make(chan struct{})

	// 工作 goroutine
	go worker("Worker-1", jobs, done)

	// 发送一些任务
	for i := 1; i <= 3; i++ {
		jobs <- i
	}

	// 模拟：1.5秒后发送退出信号
	time.Sleep(time.Millisecond * 1500)
	fmt.Println("\n>>> 发送退出信号 <<<")
	close(done)

	time.Sleep(time.Millisecond * 500) // 等待清理完成
	fmt.Println("✓ 程序优雅退出\n")
}

func worker(name string, jobs <-chan int, done <-chan struct{}) {
	fmt.Printf("%s 启动\n", name)

	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("%s: jobs channel 已关闭\n", name)
				return
			}
			fmt.Printf("  %s 处理任务 %d\n", name, job)
			time.Sleep(time.Millisecond * 500)

		case <-done:
			fmt.Printf("  %s 收到退出信号，清理资源...\n", name)
			fmt.Printf("  %s 退出\n", name)
			return
		}
	}
}

// ==================== 4. 多路监听 ====================
func multiplexing() {
	fmt.Println("========== 4. 多路监听 ==========")

	ch1 := make(chan string)
	ch2 := make(chan string)
	ch3 := make(chan string)
	done := make(chan struct{})

	// 启动多个数据源
	go source("源1", ch1, time.Millisecond*300)
	go source("源2", ch2, time.Millisecond*500)
	go source("源3", ch3, time.Millisecond*700)

	// 2秒后停止
	go func() {
		time.Sleep(time.Second * 2)
		close(done)
	}()

	fmt.Println("同时监听 3 个数据源：")

	for {
		select {
		case msg := <-ch1:
			fmt.Printf("  [CH1] %s\n", msg)
		case msg := <-ch2:
			fmt.Printf("  [CH2] %s\n", msg)
		case msg := <-ch3:
			fmt.Printf("  [CH3] %s\n", msg)
		case <-done:
			fmt.Println("\n停止监听")
			return
		}
	}
}

func source(name string, ch chan<- string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	count := 0
	for range ticker.C {
		count++
		ch <- fmt.Sprintf("%s-消息%d", name, count)
	}
}

// ==================== 5. 优先级选择 ====================
func prioritySelect() {
	fmt.Println("\n========== 5. 优先级选择 ==========")

	highPriority := make(chan string, 5)
	lowPriority := make(chan string, 5)

	// 填充数据
	highPriority <- "高优先级-1"
	lowPriority <- "低优先级-1"
	highPriority <- "高优先级-2"
	lowPriority <- "低优先级-2"

	fmt.Println("处理任务（优先处理高优先级）：")

	for i := 0; i < 4; i++ {
		// 先检查高优先级
		select {
		case msg := <-highPriority:
			fmt.Printf("  ⭐ %s\n", msg)
			continue
		default:
			// 高优先级无数据，检查低优先级
		}

		// 再检查低优先级
		select {
		case msg := <-lowPriority:
			fmt.Printf("  📄 %s\n", msg)
		default:
			fmt.Println("  两个队列都为空")
		}
	}

	fmt.Println("\n💡 说明:")
	fmt.Println("   - 使用嵌套 select 实现优先级")
	fmt.Println("   - 先尝试高优先级，失败后再尝试低优先级")
	fmt.Println("   - 适合任务队列、消息处理等场景\n")
}

// ==================== 6. Fan-in 模式 ====================
func fanInPattern() {
	fmt.Println("========== 6. Fan-in 模式（多源合并）==========")

	// 创建多个输入源
	input1 := producer("生产者1", 3, time.Millisecond*300)
	input2 := producer("生产者2", 3, time.Millisecond*500)
	input3 := producer("生产者3", 3, time.Millisecond*700)

	// 合并到一个 channel
	output := fanIn(input1, input2, input3)

	fmt.Println("从合并后的 channel 接收：")

	// 接收所有数据
	count := 0
	for msg := range output {
		count++
		fmt.Printf("  [%d] %s\n", count, msg)
	}

	fmt.Println("\n✓ 所有数据接收完毕")
}

// 生产者：生成指定数量的消息
func producer(name string, count int, delay time.Duration) <-chan string {
	ch := make(chan string)

	go func() {
		defer close(ch)
		for i := 1; i <= count; i++ {
			time.Sleep(delay)
			ch <- fmt.Sprintf("%s-消息%d", name, i)
		}
	}()

	return ch
}

// Fan-in：合并多个 channel 到一个
func fanIn(inputs ...<-chan string) <-chan string {
	output := make(chan string)

	// 为每个输入 channel 启动一个 goroutine
	for _, input := range inputs {
		go func(ch <-chan string) {
			for msg := range ch {
				output <- msg
			}
		}(input)
	}

	// 等待所有输入 channel 关闭后，关闭输出 channel
	go func() {
		// 这里简化了，实际应该用 sync.WaitGroup
		time.Sleep(time.Second * 3)
		close(output)
	}()

	return output
}

/*
==================== 核心模式总结 ====================

1. 定时器模式：
   ticker := time.NewTicker(interval)
   defer ticker.Stop()

   for {
       select {
       case <-ticker.C:
           // 定时任务
       case <-done:
           return
       }
   }

2. 心跳模式：
   heartbeat := time.NewTicker(1 * time.Second)

   select {
   case data := <-dataStream:
       // 处理数据
   case <-heartbeat.C:
       // 发送心跳
   }

3. 优雅退出：
   done := make(chan struct{})

   select {
   case job := <-jobs:
       // 处理任务
   case <-done:
       // 清理并退出
   }

4. 多路监听：
   select {
   case msg := <-ch1:
       // 处理 ch1
   case msg := <-ch2:
       // 处理 ch2
   case msg := <-ch3:
       // 处理 ch3
   }

5. 优先级选择：
   select {
   case msg := <-highPriority:
       // 高优先级
   default:
       select {
       case msg := <-lowPriority:
           // 低优先级
       default:
       }
   }

6. Fan-in 模式：
   func fanIn(inputs ...<-chan T) <-chan T {
       output := make(chan T)
       for _, input := range inputs {
           go func(ch <-chan T) {
               for msg := range ch {
                   output <- msg
               }
           }(input)
       }
       return output
   }

==================== 最佳实践 ====================

✅ Do:
   - 总是 defer ticker.Stop()
   - 提供优雅退出机制（done channel）
   - 合理设置超时时间
   - 检查 channel 是否关闭
   - 使用 WaitGroup 协调 goroutine

❌ Don't:
   - 不要忘记停止 ticker
   - 不要在循环外判断 done
   - 不要阻塞 select 的 case
   - 不要在 select 中做耗时操作
   - 不要忽略资源清理

==================== 实际应用 ====================

1. Web 服务器：
   select {
   case req := <-requestQueue:
       handleRequest(req)
   case <-shutdownSignal:
       server.Shutdown()
   }

2. 任务调度器：
   select {
   case task := <-highPriority:
       execute(task)
   case task := <-normalPriority:
       execute(task)
   case <-ticker.C:
       checkHealth()
   }

3. 消息队列：
   select {
   case msg := <-topic1:
       process(msg, topic1)
   case msg := <-topic2:
       process(msg, topic2)
   case <-heartbeat.C:
       sendHeartbeat()
   }

==================== 性能优化 ====================

1. 避免goroutine泄漏：
   - 总是提供退出机制
   - 使用 context 传递取消信号
   - 用 WaitGroup 等待 goroutine 完成

2. 减少阻塞：
   - 使用带缓冲的 channel
   - 合理设置超时时间
   - 避免在 select 中做耗时操作

3. 资源管理：
   - 及时停止 ticker
   - 关闭不再使用的 channel
   - 使用 defer 确保清理

==================== 下一步学习 ====================

掌握这些模式后，学习：
   → 05_select_practical.go (实战综合应用)
*/
