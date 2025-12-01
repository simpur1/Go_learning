package main

import (
	"fmt"
	"math/rand"
	"time"
)

/*
==================== 生产者-消费者模式 ====================

这是最经典的并发模式之一，广泛应用于：
- 任务队列
- 消息系统
- 数据处理管道
- 解耦生产和消费逻辑

本文件演示：
1. 单生产者-单消费者
2. 多生产者-单消费者
3. 单生产者-多消费者
4. 多生产者-多消费者
5. 带缓冲的生产消费
6. 优雅关闭
*/

func main() {
	fmt.Println("========== 生产者-消费者模式 ==========\n")

	// 1. 单生产者-单消费者
	singleProducerConsumer()

	// 2. 多生产者-单消费者
	multiProducerSingleConsumer()

	// 3. 单生产者-多消费者
	singleProducerMultiConsumer()

	// 4. 多生产者-多消费者
	multiProducerMultiConsumer()

	// 5. 带缓冲的生产消费
	bufferedProducerConsumer()

	// 6. 优雅关闭
	gracefulShutdown()
}

// ==================== 1. 单生产者-单消费者 ====================
func singleProducerConsumer() {
	fmt.Println("========== 1. 单生产者-单消费者 ==========")

	jobs := make(chan int, 5)
	done := make(chan bool)

	// 生产者
	go func() {
		fmt.Println("生产者: 开始生产...")
		for i := 1; i <= 5; i++ {
			fmt.Printf("生产者: 生产任务 %d\n", i)
			jobs <- i
			time.Sleep(time.Millisecond * 300)
		}
		close(jobs)
		fmt.Println("生产者: 完成，关闭channel")
	}()

	// 消费者
	go func() {
		fmt.Println("消费者: 开始消费...")
		for job := range jobs {
			fmt.Printf("消费者: 处理任务 %d...\n", job)
			time.Sleep(time.Millisecond * 500) // 模拟处理时间
			fmt.Printf("消费者: 完成任务 %d\n", job)
		}
		fmt.Println("消费者: 所有任务完成")
		done <- true
	}()

	<-done
	fmt.Println("✓ 单生产者-单消费者完成\n")
}

// ==================== 2. 多生产者-单消费者 ====================
func multiProducerSingleConsumer() {
	fmt.Println("========== 2. 多生产者-单消费者 ==========")

	jobs := make(chan int, 10)
	done := make(chan bool)

	numProducers := 3

	// 启动多个生产者
	for i := 1; i <= numProducers; i++ {
		go producer(i, jobs, 3)
	}

	// 关闭协调器：等所有生产者完成后关闭jobs
	go func() {
		// 等待所有生产者完成（简化版，实际应用用sync.WaitGroup）
		time.Sleep(time.Second * 2)
		close(jobs)
		fmt.Println("所有生产者完成，关闭jobs channel")
	}()

	// 单个消费者
	go func() {
		for job := range jobs {
			fmt.Printf("  消费者: 处理任务 %d\n", job)
			time.Sleep(time.Millisecond * 200)
		}
		done <- true
	}()

	<-done
	fmt.Println("✓ 多生产者-单消费者完成\n")
}

// 生产者函数
func producer(id int, jobs chan<- int, count int) {
	for i := 1; i <= count; i++ {
		job := id*100 + i // 生成唯一任务ID
		fmt.Printf("生产者 %d: 生产任务 %d\n", id, job)
		jobs <- job
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(500)))
	}
	fmt.Printf("生产者 %d: 完成\n", id)
}

// ==================== 3. 单生产者-多消费者 ====================
func singleProducerMultiConsumer() {
	fmt.Println("========== 3. 单生产者-多消费者 ==========")

	jobs := make(chan int, 10)
	results := make(chan int, 10)

	numConsumers := 3

	// 单个生产者
	go func() {
		for i := 1; i <= 9; i++ {
			fmt.Printf("生产者: 生产任务 %d\n", i)
			jobs <- i
			time.Sleep(time.Millisecond * 100)
		}
		close(jobs)
		fmt.Println("生产者: 完成")
	}()

	// 启动多个消费者
	for i := 1; i <= numConsumers; i++ {
		go consumer(i, jobs, results)
	}

	// 收集结果
	go func() {
		time.Sleep(time.Second * 2)
		close(results)
	}()

	fmt.Println("\n收集结果:")
	for result := range results {
		fmt.Printf("  结果: %d\n", result)
	}

	fmt.Println("✓ 单生产者-多消费者完成\n")
}

// 消费者函数
func consumer(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("  消费者 %d: 处理任务 %d\n", id, job)
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(500)))
		results <- job * 2 // 处理结果
	}
	fmt.Printf("  消费者 %d: 完成\n", id)
}

// ==================== 4. 多生产者-多消费者 ====================
func multiProducerMultiConsumer() {
	fmt.Println("========== 4. 多生产者-多消费者 ==========")

	jobs := make(chan string, 20)
	results := make(chan string, 20)

	numProducers := 2
	numConsumers := 3

	// 启动生产者
	for i := 1; i <= numProducers; i++ {
		go stringProducer(i, jobs, 5)
	}

	// 关闭协调
	go func() {
		time.Sleep(time.Second * 2)
		close(jobs)
	}()

	// 启动消费者
	for i := 1; i <= numConsumers; i++ {
		go stringConsumer(i, jobs, results)
	}

	// 收集结果
	go func() {
		time.Sleep(time.Second * 3)
		close(results)
	}()

	fmt.Println("处理结果:")
	for result := range results {
		fmt.Printf("  %s\n", result)
	}

	fmt.Println("✓ 多生产者-多消费者完成\n")
}

func stringProducer(id int, jobs chan<- string, count int) {
	for i := 1; i <= count; i++ {
		job := fmt.Sprintf("P%d-Job%d", id, i)
		jobs <- job
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(300)))
	}
}

func stringConsumer(id int, jobs <-chan string, results chan<- string) {
	for job := range jobs {
		result := fmt.Sprintf("C%d处理了%s", id, job)
		results <- result
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(400)))
	}
}

// ==================== 5. 带缓冲的生产消费 ====================
func bufferedProducerConsumer() {
	fmt.Println("========== 5. 带缓冲的生产消费 ==========")

	// 缓冲区大小会影响性能
	bufferSize := 5
	jobs := make(chan int, bufferSize)
	done := make(chan bool)

	// 快速生产者
	go func() {
		for i := 1; i <= 10; i++ {
			jobs <- i
			fmt.Printf("生产者: 生产 %d (缓冲区: %d/%d)\n", i, len(jobs), cap(jobs))
			time.Sleep(time.Millisecond * 50) // 生产快
		}
		close(jobs)
	}()

	// 慢速消费者
	go func() {
		for job := range jobs {
			fmt.Printf("  消费者: 消费 %d\n", job)
			time.Sleep(time.Millisecond * 200) // 消费慢
		}
		done <- true
	}()

	<-done

	fmt.Println("\n✅ 缓冲区作用：")
	fmt.Println("   - 解耦生产和消费速度")
	fmt.Println("   - 减少goroutine阻塞")
	fmt.Println("   - 提高系统吞吐量")
	fmt.Println("   - 缓冲区太小: 生产者阻塞")
	fmt.Println("   - 缓冲区太大: 占用内存\n")
}

// ==================== 6. 优雅关闭 ====================
func gracefulShutdown() {
	fmt.Println("========== 6. 优雅关闭 ==========")

	jobs := make(chan int, 5)
	results := make(chan int, 5)
	done := make(chan struct{})

	// 生产者
	go func() {
		defer close(jobs) // 确保关闭
		for i := 1; i <= 5; i++ {
			select {
			case jobs <- i:
				fmt.Printf("生产者: 发送 %d\n", i)
			case <-done:
				fmt.Println("生产者: 收到关闭信号，停止生产")
				return
			}
			time.Sleep(time.Millisecond * 200)
		}
		fmt.Println("生产者: 完成")
	}()

	// 消费者
	go func() {
		defer close(results)
		for {
			select {
			case job, ok := <-jobs:
				if !ok {
					fmt.Println("  消费者: jobs已关闭，退出")
					return
				}
				fmt.Printf("  消费者: 处理 %d\n", job)
				results <- job * 2
			case <-done:
				fmt.Println("  消费者: 收到关闭信号，停止消费")
				return
			}
		}
	}()

	// 模拟：2秒后强制关闭
	time.Sleep(time.Second * 2)
	fmt.Println("\n主程序: 发送关闭信号")
	close(done)

	time.Sleep(time.Millisecond * 500)
	fmt.Println("\n✅ 优雅关闭要点：")
	fmt.Println("   - 生产者负责关闭jobs channel")
	fmt.Println("   - 使用done channel广播关闭信号")
	fmt.Println("   - 消费者检查channel是否关闭")
	fmt.Println("   - 使用defer确保资源释放")
	fmt.Println("   - 给足够时间让goroutine清理\n")
}

/*
==================== 核心要点总结 ====================

1. 基本模式：
   jobs := make(chan T)

   生产者:
   for item := range data {
       jobs <- item
   }
   close(jobs)  // ⚠️ 只有生产者关闭

   消费者:
   for job := range jobs {
       process(job)
   }

2. 多生产者处理：
   - 使用sync.WaitGroup等待所有生产者
   - 所有生产者完成后再关闭channel
   - 避免多个goroutine关闭同一channel

3. 多消费者处理：
   - 多个goroutine从同一channel接收
   - Go运行时保证并发安全
   - 任务会自动分配到不同消费者

4. 缓冲区选择：
   - 生产>消费：需要较大缓冲
   - 生产<消费：小缓冲即可
   - 平衡内存和性能

5. 优雅关闭：
   - 使用done channel
   - 生产者关闭jobs
   - 消费者检查channel状态
   - 给足够时间清理

==================== 实战建议 ====================

✅ Do:
   - 明确谁负责关闭channel
   - 使用缓冲避免阻塞
   - 实现优雅关闭机制
   - 处理done信号
   - 使用sync.WaitGroup协调

❌ Don't:
   - 从消费者关闭channel
   - 忘记关闭channel（goroutine泄漏）
   - 缓冲区过大（内存浪费）
   - 缺少超时控制
   - 忽略错误处理

==================== 应用场景 ====================

✅ 适用:
   - Web服务器请求处理
   - 日志收集系统
   - 消息队列
   - 批处理任务
   - 数据ETL流程

✅ 优势:
   - 解耦生产和消费
   - 提高并发性能
   - 自动负载均衡
   - 易于扩展

==================== 下一步 ====================

掌握生产者-消费者后，继续学习：
   → 04_worker_pool.go (固定数量worker的高级模式)
   → 05_pipeline.go (多阶段数据处理)
*/
