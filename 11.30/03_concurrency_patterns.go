package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

/*
==================== Go 并发模式完全指南 ====================

常见并发模式：
1. Worker Pool（工作池）- 固定数量的worker处理任务
2. Pipeline（管道）- 多阶段数据处理
3. Fan-out/Fan-in（扇出/扇入）- 并行处理后合并结果
4. Timeout（超时）- 限制操作时间
5. Rate Limiting（限流）- 控制请求速率
6. Semaphore（信号量）- 限制并发数量

这些模式是Go并发编程的核心！
*/

// ==================== 1. Worker Pool 模式 ====================

func workerPool() {
	fmt.Println("========== 1. Worker Pool 模式 ==========")

	const numWorkers = 3
	const numJobs = 10

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// 启动worker
	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				fmt.Printf("Worker %d 处理任务 %d\n", id, job)
				time.Sleep(time.Millisecond * 500)
				results <- job * 2
			}
			fmt.Printf("Worker %d 退出\n", id)
		}(w)
	}

	// 发送任务
	go func() {
		for j := 1; j <= numJobs; j++ {
			jobs <- j
		}
		close(jobs) // 关闭jobs，worker会退出
	}()

	// 等待所有worker完成
	go func() {
		wg.Wait()
		close(results) // 所有worker完成后关闭results
	}()

	// 收集结果
	for result := range results {
		fmt.Printf("收到结果: %d\n", result)
	}

	fmt.Println("\nWorker Pool优势：")
	fmt.Println("1. 控制并发数量，避免资源耗尽")
	fmt.Println("2. 复用goroutine，减少创建开销")
	fmt.Println("3. 任务队列解耦生产者和消费者")

	fmt.Println()
}

// ==================== 2. Pipeline 模式 ====================

// 第一阶段：生成数字
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

// 第二阶段：平方
func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

// 第三阶段：过滤偶数
func filterEven(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
		close(out)
	}()
	return out
}

func pipelinePattern() {
	fmt.Println("========== 2. Pipeline 模式 ==========")

	// 组装管道
	numbers := generate(1, 2, 3, 4, 5, 6)
	squared := square(numbers)
	evens := filterEven(squared)

	// 消费结果
	fmt.Println("偶数的平方:")
	for n := range evens {
		fmt.Println(n)
	}

	fmt.Println("\nPipeline优势：")
	fmt.Println("1. 分阶段处理，职责清晰")
	fmt.Println("2. 流式处理，内存友好")
	fmt.Println("3. 易于组合和复用")

	fmt.Println()
}

// ==================== 3. Fan-out/Fan-in 模式 ====================

// Fan-out：一个输入分发到多个处理器
func fanOut(in <-chan int, numWorkers int) []<-chan int {
	channels := make([]<-chan int, numWorkers)
	for i := 0; i < numWorkers; i++ {
		channels[i] = fanWorker(in)
	}
	return channels
}

func fanWorker(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			time.Sleep(time.Millisecond * time.Duration(rand.Intn(100)))
			out <- n * n
		}
	}()
	return out
}

// Fan-in：多个输出合并到一个通道
func fanIn(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for n := range c {
				out <- n
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func fanOutFanInPattern() {
	fmt.Println("========== 3. Fan-out/Fan-in 模式 ==========")

	// 生成输入
	in := generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)

	// Fan-out：3个worker并行处理
	workers := fanOut(in, 3)

	// Fan-in：合并结果
	results := fanIn(workers...)

	// 收集结果
	fmt.Println("并行计算结果:")
	for result := range results {
		fmt.Println(result)
	}

	fmt.Println("\nFan-out/Fan-in优势：")
	fmt.Println("1. 充分利用多核CPU")
	fmt.Println("2. 加速计算密集型任务")
	fmt.Println("3. 灵活调整worker数量")

	fmt.Println()
}

// ==================== 4. Timeout 模式 ====================

func doWork(ctx context.Context) <-chan string {
	result := make(chan string, 1)

	go func() {
		// 模拟耗时操作
		time.Sleep(time.Second * 2)

		select {
		case <-ctx.Done():
			// Context已取消，不发送结果
			return
		case result <- "工作完成":
		}
	}()

	return result
}

func timeoutPattern() {
	fmt.Println("========== 4. Timeout 模式 ==========")

	// 场景1：操作在超时前完成
	fmt.Println("场景1：超时3秒，操作2秒")
	ctx1, cancel1 := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel1()

	select {
	case result := <-doWork(ctx1):
		fmt.Println("成功:", result)
	case <-ctx1.Done():
		fmt.Println("超时:", ctx1.Err())
	}

	// 场景2：操作超时
	fmt.Println("\n场景2：超时1秒，操作2秒")
	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second*1)
	defer cancel2()

	select {
	case result := <-doWork(ctx2):
		fmt.Println("成功:", result)
	case <-ctx2.Done():
		fmt.Println("超时:", ctx2.Err())
	}

	fmt.Println("\nTimeout模式要点：")
	fmt.Println("1. 使用Context.WithTimeout")
	fmt.Println("2. select监听Done()通道")
	fmt.Println("3. 及时清理资源")

	fmt.Println()
}

// ==================== 5. Rate Limiting 模式 ====================

func rateLimiting() {
	fmt.Println("========== 5. Rate Limiting 限流模式 ==========")

	// 方式1：固定速率（每200ms一个）
	fmt.Println("方式1：固定速率限流")
	limiter := time.Tick(time.Millisecond * 200)

	requests := make([]int, 5)
	for i := range requests {
		<-limiter // 等待限流器
		fmt.Printf("请求 %d 在 %v 处理\n", i+1, time.Now().Format("15:04:05.000"))
	}

	// 方式2：突发流量（允许一定的突发）
	fmt.Println("\n方式2：突发限流（允许3个突发）")
	burstyLimiter := make(chan time.Time, 3)

	// 预填充3个
	for i := 0; i < 3; i++ {
		burstyLimiter <- time.Now()
	}

	// 每200ms补充一个
	go func() {
		for t := range time.Tick(time.Millisecond * 200) {
			burstyLimiter <- t
		}
	}()

	// 发送5个请求
	burstyRequests := make([]int, 5)
	for i := range burstyRequests {
		<-burstyLimiter
		fmt.Printf("请求 %d 在 %v 处理\n", i+1, time.Now().Format("15:04:05.000"))
	}

	fmt.Println("\nRate Limiting应用：")
	fmt.Println("1. API限流，保护服务器")
	fmt.Println("2. 控制爬虫速度")
	fmt.Println("3. 数据库连接控制")

	fmt.Println()
}

// ==================== 6. Semaphore 信号量模式 ====================

type Semaphore chan struct{}

func NewSemaphore(max int) Semaphore {
	return make(Semaphore, max)
}

func (s Semaphore) Acquire() {
	s <- struct{}{}
}

func (s Semaphore) Release() {
	<-s
}

func semaphorePattern() {
	fmt.Println("========== 6. Semaphore 信号量模式 ==========")

	// 最多3个并发
	sem := NewSemaphore(3)
	var wg sync.WaitGroup

	// 10个任务
	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			sem.Acquire() // 获取信号量
			fmt.Printf("任务 %d 开始执行\n", id)
			time.Sleep(time.Second * 1)
			fmt.Printf("任务 %d 完成\n", id)
			sem.Release() // 释放信号量
		}(i)
	}

	wg.Wait()

	fmt.Println("\nSemaphore用途：")
	fmt.Println("1. 限制并发数量")
	fmt.Println("2. 资源池管理")
	fmt.Println("3. 数据库连接限制")

	fmt.Println()
}

// ==================== 7. Select 多路复用模式 ====================

func selectPattern() {
	fmt.Println("========== 7. Select 多路复用模式 ==========")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(time.Second * 1)
		ch1 <- "来自ch1"
	}()

	go func() {
		time.Sleep(time.Second * 2)
		ch2 <- "来自ch2"
	}()

	// 同时监听多个通道
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("收到:", msg1)
		case msg2 := <-ch2:
			fmt.Println("收到:", msg2)
		case <-time.After(time.Second * 3):
			fmt.Println("超时")
		}
	}

	fmt.Println("\nSelect特点：")
	fmt.Println("1. 同时等待多个通道")
	fmt.Println("2. 哪个先就绪执行哪个")
	fmt.Println("3. 可以设置default非阻塞")
	fmt.Println("4. 可以结合超时使用")

	fmt.Println()
}

// ==================== 8. 实战：并发下载器 ====================

func download(url string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result := make(chan string, 1)
	errChan := make(chan error, 1)

	go func() {
		// 模拟下载
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(1000)))

		select {
		case <-ctx.Done():
			errChan <- ctx.Err()
		default:
			result <- fmt.Sprintf("Downloaded: %s", url)
		}
	}()

	select {
	case res := <-result:
		return res, nil
	case err := <-errChan:
		return "", err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func concurrentDownloader() {
	fmt.Println("========== 8. 实战：并发下载器 ==========")

	urls := []string{
		"https://example.com/file1",
		"https://example.com/file2",
		"https://example.com/file3",
		"https://example.com/file4",
		"https://example.com/file5",
	}

	// 使用Worker Pool模式
	const numWorkers = 3
	jobs := make(chan string, len(urls))
	results := make(chan string, len(urls))

	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for url := range jobs {
				result, err := download(url, time.Second*2)
				if err != nil {
					results <- fmt.Sprintf("Worker %d: Failed %s - %v", id, url, err)
				} else {
					results <- fmt.Sprintf("Worker %d: %s", id, result)
				}
			}
		}(w)
	}

	// 发送任务
	go func() {
		for _, url := range urls {
			jobs <- url
		}
		close(jobs)
	}()

	// 等待完成
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集结果
	for result := range results {
		fmt.Println(result)
	}

	fmt.Println()
}

// ==================== 9. 实战：数据聚合器 ====================

type Result struct {
	Source string
	Data   string
	Error  error
}

func fetchFromAPI(source string) Result {
	// 模拟API调用
	time.Sleep(time.Millisecond * time.Duration(rand.Intn(500)))

	if rand.Float32() < 0.8 { // 80%成功率
		return Result{
			Source: source,
			Data:   fmt.Sprintf("数据来自%s", source),
		}
	}
	return Result{
		Source: source,
		Error:  fmt.Errorf("API %s 失败", source),
	}
}

func dataAggregator() {
	fmt.Println("========== 9. 实战：数据聚合器 ==========")

	sources := []string{"API1", "API2", "API3", "API4"}
	results := make(chan Result, len(sources))

	// 并发获取数据
	var wg sync.WaitGroup
	for _, source := range sources {
		wg.Add(1)
		go func(src string) {
			defer wg.Done()
			results <- fetchFromAPI(src)
		}(source)
	}

	// 等待所有完成
	go func() {
		wg.Wait()
		close(results)
	}()

	// 聚合结果
	var successCount, failCount int
	for result := range results {
		if result.Error != nil {
			failCount++
			fmt.Printf("❌ %s: %v\n", result.Source, result.Error)
		} else {
			successCount++
			fmt.Printf("✅ %s: %s\n", result.Source, result.Data)
		}
	}

	fmt.Printf("\n成功: %d, 失败: %d\n", successCount, failCount)
	fmt.Println()
}

// ==================== 10. 总结 ====================

func main() {
	rand.Seed(time.Now().UnixNano())

	workerPool()           // Worker Pool
	pipelinePattern()      // Pipeline
	fanOutFanInPattern()   // Fan-out/Fan-in
	timeoutPattern()       // Timeout
	rateLimiting()         // Rate Limiting
	semaphorePattern()     // Semaphore
	selectPattern()        // Select多路复用
	concurrentDownloader() // 并发下载器
	dataAggregator()       // 数据聚合器

	fmt.Println("==================== 并发模式总结 ====================")
	fmt.Println("1. Worker Pool    - 固定worker数量处理任务队列")
	fmt.Println("2. Pipeline       - 多阶段流式处理")
	fmt.Println("3. Fan-out/Fan-in - 并行处理后合并")
	fmt.Println("4. Timeout        - Context控制超时")
	fmt.Println("5. Rate Limiting  - 控制速率")
	fmt.Println("6. Semaphore      - 限制并发数")
	fmt.Println("7. Select         - 多路复用")
	fmt.Println()
	fmt.Println("🎯 掌握这些模式，你就掌握了Go并发编程的精髓！")
}
