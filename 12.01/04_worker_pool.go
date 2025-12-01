package main

import (
	"fmt"
	"sync"
	"time"
)

/*
==================== Worker Pool 模式 ====================

Worker Pool 是一种常用的并发模式，用于：
- 限制并发goroutine数量
- 复用worker避免频繁创建销毁
- 控制系统资源使用
- 提高任务处理效率

应用场景：
- API请求处理
- 批量数据处理
- 图片/视频处理
- 爬虫任务
- 文件处理

本文件演示：
1. 基础Worker Pool
2. 带结果收集的Worker Pool
3. 带错误处理的Worker Pool
4. 动态调整的Worker Pool
5. 优雅关闭的Worker Pool
*/

func main() {
	fmt.Println("========== Worker Pool 模式 ==========\n")

	// 1. 基础Worker Pool
	basicWorkerPool()

	// 2. 带结果收集
	workerPoolWithResults()

	// 3. 带错误处理
	workerPoolWithErrors()

	// 4. 优雅关闭
	gracefulWorkerPool()

	// 5. 完整实战示例
	practicalWorkerPool()
}

// ==================== 1. 基础Worker Pool ====================
func basicWorkerPool() {
	fmt.Println("========== 1. 基础Worker Pool ==========")

	const numWorkers = 3
	const numJobs = 10

	jobs := make(chan int, numJobs)
	var wg sync.WaitGroup

	// 启动worker pool
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, &wg)
	}

	// 发送任务
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs) // 所有任务发送完毕

	// 等待所有worker完成
	wg.Wait()
	fmt.Println("✓ 所有任务完成\n")
}

// worker函数
func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker %d: 开始任务 %d\n", id, job)
		time.Sleep(time.Millisecond * 500) // 模拟处理时间
		fmt.Printf("Worker %d: 完成任务 %d\n", id, job)
	}
	fmt.Printf("Worker %d: 退出\n", id)
}

// ==================== 2. 带结果收集的Worker Pool ====================
func workerPoolWithResults() {
	fmt.Println("========== 2. 带结果收集的Worker Pool ==========")

	const numWorkers = 3
	const numJobs = 9

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// 启动workers
	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				fmt.Printf("Worker %d: 处理 %d\n", id, job)
				results <- job * 2 // 处理结果
				time.Sleep(time.Millisecond * 300)
			}
		}(w)
	}

	// 发送任务
	go func() {
		for j := 1; j <= numJobs; j++ {
			jobs <- j
		}
		close(jobs)
	}()

	// 等待所有worker完成，然后关闭results
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集结果
	fmt.Println("\n收集结果:")
	for result := range results {
		fmt.Printf("  结果: %d\n", result)
	}
	fmt.Println("✓ 结果收集完成\n")
}

// ==================== 3. 带错误处理的Worker Pool ====================

type Job struct {
	ID    int
	Value int
}

type Result struct {
	Job   Job
	Value int
	Error error
}

func workerPoolWithErrors() {
	fmt.Println("========== 3. 带错误处理的Worker Pool ==========")

	const numWorkers = 3
	jobs := make(chan Job, 10)
	results := make(chan Result, 10)

	// 启动workers
	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go errorHandlingWorker(w, jobs, results, &wg)
	}

	// 发送任务（包含一些会出错的）
	go func() {
		for i := 1; i <= 10; i++ {
			jobs <- Job{ID: i, Value: i}
		}
		close(jobs)
	}()

	// 关闭results
	go func() {
		wg.Wait()
		close(results)
	}()

	// 处理结果和错误
	successCount := 0
	errorCount := 0
	for result := range results {
		if result.Error != nil {
			fmt.Printf("  ❌ 任务 %d 失败: %v\n", result.Job.ID, result.Error)
			errorCount++
		} else {
			fmt.Printf("  ✓ 任务 %d 成功: %d\n", result.Job.ID, result.Value)
			successCount++
		}
	}

	fmt.Printf("\n统计: 成功=%d, 失败=%d\n\n", successCount, errorCount)
}

func errorHandlingWorker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		// 模拟处理（偶数任务会失败）
		if job.Value%2 == 0 {
			results <- Result{
				Job:   job,
				Error: fmt.Errorf("偶数任务失败"),
			}
		} else {
			time.Sleep(time.Millisecond * 200)
			results <- Result{
				Job:   job,
				Value: job.Value * 100,
				Error: nil,
			}
		}
	}
}

// ==================== 4. 优雅关闭的Worker Pool ====================
func gracefulWorkerPool() {
	fmt.Println("========== 4. 优雅关闭的Worker Pool ==========")

	const numWorkers = 3
	jobs := make(chan int, 10)
	done := make(chan struct{})
	var wg sync.WaitGroup

	// 启动workers
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go gracefulWorker(w, jobs, done, &wg)
	}

	// 发送任务
	go func() {
		for i := 1; i <= 20; i++ {
			select {
			case jobs <- i:
				fmt.Printf("发送任务 %d\n", i)
			case <-done:
				fmt.Println("收到关闭信号，停止发送任务")
				return
			}
			time.Sleep(time.Millisecond * 100)
		}
		close(jobs)
	}()

	// 2秒后触发关闭
	time.Sleep(time.Second * 2)
	fmt.Println("\n>>> 触发优雅关闭 <<<")
	close(done)

	// 等待workers完成
	wg.Wait()
	fmt.Println("✓ 所有worker已退出\n")
}

func gracefulWorker(id int, jobs <-chan int, done <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("Worker %d: jobs channel关闭，退出\n", id)
				return
			}
			fmt.Printf("Worker %d: 处理任务 %d\n", id, job)
			time.Sleep(time.Millisecond * 300)
		case <-done:
			fmt.Printf("Worker %d: 收到done信号，退出\n", id)
			return
		}
	}
}

// ==================== 5. 完整实战示例：批量图片处理 ====================
type Image struct {
	ID   int
	Name string
	Data []byte
}

type ProcessedImage struct {
	Image
	Status  string
	Error   error
	Workers int
}

func practicalWorkerPool() {
	fmt.Println("========== 5. 实战：批量图片处理Worker Pool ==========")

	const numWorkers = 4
	const numImages = 12

	images := make(chan Image, numImages)
	results := make(chan ProcessedImage, numImages)
	var wg sync.WaitGroup

	// 启动worker pool
	fmt.Printf("启动 %d 个workers...\n", numWorkers)
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go imageProcessWorker(w, images, results, &wg)
	}

	// 生成模拟图片任务
	go func() {
		for i := 1; i <= numImages; i++ {
			images <- Image{
				ID:   i,
				Name: fmt.Sprintf("image_%d.jpg", i),
				Data: make([]byte, 1024), // 模拟图片数据
			}
		}
		close(images)
	}()

	// 关闭results
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集并统计结果
	processed := 0
	failed := 0
	fmt.Println("\n处理进度:")
	for result := range results {
		if result.Error != nil {
			fmt.Printf("  ❌ %s 处理失败: %v\n", result.Name, result.Error)
			failed++
		} else {
			fmt.Printf("  ✓ %s 处理成功 (Worker %d)\n", result.Name, result.Workers)
			processed++
		}
	}

	fmt.Printf("\n统计:\n")
	fmt.Printf("  总任务: %d\n", numImages)
	fmt.Printf("  成功: %d\n", processed)
	fmt.Printf("  失败: %d\n", failed)
	fmt.Printf("  Workers: %d\n", numWorkers)
	fmt.Println("\n✓ 批量处理完成")
}

func imageProcessWorker(id int, images <-chan Image, results chan<- ProcessedImage, wg *sync.WaitGroup) {
	defer wg.Done()
	for img := range images {
		// 模拟图片处理
		time.Sleep(time.Millisecond * 400)

		// 模拟偶尔失败
		var err error
		status := "processed"
		if img.ID%5 == 0 {
			err = fmt.Errorf("处理失败")
			status = "failed"
		}

		results <- ProcessedImage{
			Image:   img,
			Status:  status,
			Error:   err,
			Workers: id,
		}
	}
}

/*
==================== 核心要点总结 ====================

1. Worker Pool 结构：
   jobs := make(chan T)
   results := make(chan R)

   for w := 1; w <= numWorkers; w++ {
       go worker(w, jobs, results)
   }

2. 任务分发：
   for job := range data {
       jobs <- job
   }
   close(jobs)

3. 结果收集：
   go func() {
       wg.Wait()
       close(results)
   }()

   for result := range results {
       // 处理结果
   }

4. 优雅关闭：
   - 使用done channel
   - 等待workers完成
   - 关闭jobs channel
   - 关闭results channel

5. 错误处理：
   - 结果结构包含Error字段
   - 统计成功/失败数量
   - 记录错误日志

==================== 最佳实践 ====================

✅ Do:
   - 根据CPU核心数设置worker数量
   - 使用缓冲channel减少阻塞
   - 实现优雅关闭机制
   - 添加错误处理
   - 使用WaitGroup同步
   - 设置超时控制
   - 监控worker状态

❌ Don't:
   - worker数量过多（上下文切换）
   - worker数量过少（资源浪费）
   - 忘记关闭channel
   - 忽略错误处理
   - 无限制地创建goroutine

==================== 性能优化 ====================

1. Worker数量选择：
   - CPU密集: runtime.NumCPU()
   - IO密集: runtime.NumCPU() * 2-4
   - 混合型: 根据测试调整

2. 缓冲区大小：
   - 太小: 频繁阻塞
   - 太大: 占用内存
   - 建议: worker数量 * 2-4

3. 资源管理：
   - 限制并发数
   - 复用连接
   - 及时释放资源
   - 使用对象池

==================== 应用场景 ====================

✅ 适用：
   - Web服务器（处理HTTP请求）
   - 批量数据处理
   - 图片/视频转码
   - 文件解析
   - 网络爬虫
   - 消息处理

✅ 优势：
   - 控制并发数量
   - 提高资源利用率
   - 避免goroutine爆炸
   - 易于监控和管理

==================== 下一步学习 ====================

掌握Worker Pool后，继续学习：
   → 05_pipeline.go (多阶段流水线处理)
   → 06_fan_out_in.go (扇出扇入模式)
   → 07_rate_limiting.go (限流控制)
*/
