package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

/*
==================== 实战项目：并发任务调度系统 ====================

项目功能：
1. 任务队列管理
2. Worker Pool处理任务
3. 任务优先级
4. 任务超时控制
5. 结果统计
6. 优雅关闭

这个项目综合运用了：
- WaitGroup（等待）
- Mutex（保护）
- Context（超时）
- Channel（通信）
- Worker Pool（并发）
*/

// ==================== 1. 任务定义 ====================

type TaskPriority int

const (
	LowPriority TaskPriority = iota
	MediumPriority
	HighPriority
)

type Task struct {
	ID       int
	Name     string
	Priority TaskPriority
	Handler  func() (string, error)
	Timeout  time.Duration
}

type TaskResult struct {
	TaskID   int
	TaskName string
	Result   string
	Error    error
	Duration time.Duration
}

// ==================== 2. 任务调度器 ====================

type TaskScheduler struct {
	workerCount int
	tasks       chan *Task
	results     chan *TaskResult
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
	stats       *Statistics
}

// 统计信息
type Statistics struct {
	mu             sync.RWMutex
	totalTasks     int
	completedTasks int
	failedTasks    int
	totalDuration  time.Duration
}

func (s *Statistics) AddTask() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.totalTasks++
}

func (s *Statistics) AddCompleted(duration time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.completedTasks++
	s.totalDuration += duration
}

func (s *Statistics) AddFailed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failedTasks++
}

func (s *Statistics) GetStats() (int, int, int, time.Duration) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.totalTasks, s.completedTasks, s.failedTasks, s.totalDuration
}

// 创建调度器
func NewTaskScheduler(workerCount int) *TaskScheduler {
	ctx, cancel := context.WithCancel(context.Background())

	return &TaskScheduler{
		workerCount: workerCount,
		tasks:       make(chan *Task, 100),
		results:     make(chan *TaskResult, 100),
		ctx:         ctx,
		cancel:      cancel,
		stats:       &Statistics{},
	}
}

// ==================== 3. Worker实现 ====================

func (ts *TaskScheduler) worker(id int) {
	defer ts.wg.Done()

	fmt.Printf("Worker %d 启动\n", id)

	for {
		select {
		case <-ts.ctx.Done():
			fmt.Printf("Worker %d 收到关闭信号\n", id)
			return

		case task, ok := <-ts.tasks:
			if !ok {
				fmt.Printf("Worker %d 任务通道关闭\n", id)
				return
			}

			// 处理任务
			result := ts.processTask(id, task)
			ts.results <- result
		}
	}
}

func (ts *TaskScheduler) processTask(workerID int, task *Task) *TaskResult {
	fmt.Printf("Worker %d 开始处理任务 [%d] %s (优先级: %d)\n",
		workerID, task.ID, task.Name, task.Priority)

	startTime := time.Now()

	// 创建任务超时Context
	ctx, cancel := context.WithTimeout(ts.ctx, task.Timeout)
	defer cancel()

	// 执行任务
	resultChan := make(chan string, 1)
	errChan := make(chan error, 1)

	go func() {
		result, err := task.Handler()
		if err != nil {
			errChan <- err
		} else {
			resultChan <- result
		}
	}()

	// 等待结果或超时
	select {
	case result := <-resultChan:
		duration := time.Since(startTime)
		ts.stats.AddCompleted(duration)
		fmt.Printf("✅ Worker %d 完成任务 [%d] %s (耗时: %v)\n",
			workerID, task.ID, task.Name, duration)

		return &TaskResult{
			TaskID:   task.ID,
			TaskName: task.Name,
			Result:   result,
			Duration: duration,
		}

	case err := <-errChan:
		duration := time.Since(startTime)
		ts.stats.AddFailed()
		fmt.Printf("❌ Worker %d 任务失败 [%d] %s: %v\n",
			workerID, task.ID, task.Name, err)

		return &TaskResult{
			TaskID:   task.ID,
			TaskName: task.Name,
			Error:    err,
			Duration: duration,
		}

	case <-ctx.Done():
		duration := time.Since(startTime)
		ts.stats.AddFailed()
		fmt.Printf("⏱️  Worker %d 任务超时 [%d] %s (耗时: %v)\n",
			workerID, task.ID, task.Name, duration)

		return &TaskResult{
			TaskID:   task.ID,
			TaskName: task.Name,
			Error:    fmt.Errorf("任务超时"),
			Duration: duration,
		}
	}
}

// ==================== 4. 调度器控制方法 ====================

// 启动调度器
func (ts *TaskScheduler) Start() {
	fmt.Printf("启动调度器，Worker数量: %d\n", ts.workerCount)

	for i := 1; i <= ts.workerCount; i++ {
		ts.wg.Add(1)
		go ts.worker(i)
	}
}

// 提交任务
func (ts *TaskScheduler) Submit(task *Task) {
	ts.stats.AddTask()
	ts.tasks <- task
}

// 停止调度器
func (ts *TaskScheduler) Stop() {
	fmt.Println("\n关闭任务通道...")
	close(ts.tasks)

	fmt.Println("等待所有Worker完成...")
	ts.wg.Wait()

	fmt.Println("关闭结果通道...")
	close(ts.results)

	fmt.Println("调度器已停止")
}

// 优雅关闭
func (ts *TaskScheduler) Shutdown(timeout time.Duration) {
	fmt.Printf("\n开始优雅关闭（超时: %v）...\n", timeout)

	// 创建超时Context
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 关闭任务通道
	close(ts.tasks)

	// 在goroutine中等待workers完成
	done := make(chan struct{})
	go func() {
		ts.wg.Wait()
		close(done)
	}()

	// 等待完成或超时
	select {
	case <-done:
		fmt.Println("所有Worker正常退出")
		close(ts.results)
	case <-ctx.Done():
		fmt.Println("关闭超时，强制停止")
		ts.cancel() // 发送取消信号给所有worker
		time.Sleep(time.Millisecond * 100)
		close(ts.results)
	}

	fmt.Println("调度器已关闭")
}

// 获取统计信息
func (ts *TaskScheduler) PrintStats() {
	total, completed, failed, duration := ts.stats.GetStats()

	fmt.Println("\n==================== 统计信息 ====================")
	fmt.Printf("总任务数: %d\n", total)
	fmt.Printf("完成任务: %d\n", completed)
	fmt.Printf("失败任务: %d\n", failed)
	if completed > 0 {
		avgDuration := duration / time.Duration(completed)
		fmt.Printf("平均耗时: %v\n", avgDuration)
	}
	fmt.Println("================================================")
}

// ==================== 5. 示例任务 ====================

// 快速任务
func quickTask(id int) func() (string, error) {
	return func() (string, error) {
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(200)))
		return fmt.Sprintf("快速任务%d完成", id), nil
	}
}

// 慢速任务
func slowTask(id int) func() (string, error) {
	return func() (string, error) {
		time.Sleep(time.Second * time.Duration(rand.Intn(3)+1))
		return fmt.Sprintf("慢速任务%d完成", id), nil
	}
}

// 失败任务
func failTask(id int) func() (string, error) {
	return func() (string, error) {
		time.Sleep(time.Millisecond * 100)
		return "", fmt.Errorf("任务%d失败", id)
	}
}

// ==================== 6. 运行示例 ====================

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("==================== 并发任务调度系统 ====================\n")

	// 创建调度器（3个worker）
	scheduler := NewTaskScheduler(3)

	// 启动调度器
	scheduler.Start()

	// 启动结果收集器
	var resultsWg sync.WaitGroup
	resultsWg.Add(1)
	go func() {
		defer resultsWg.Done()
		for result := range scheduler.results {
			if result.Error != nil {
				fmt.Printf("📊 结果: 任务[%d] %s 失败 - %v\n",
					result.TaskID, result.TaskName, result.Error)
			} else {
				fmt.Printf("📊 结果: 任务[%d] %s - %s (耗时: %v)\n",
					result.TaskID, result.TaskName, result.Result, result.Duration)
			}
		}
	}()

	// 提交一批任务
	fmt.Println("提交任务...\n")

	// 高优先级快速任务
	for i := 1; i <= 3; i++ {
		scheduler.Submit(&Task{
			ID:       i,
			Name:     fmt.Sprintf("高优先级%d", i),
			Priority: HighPriority,
			Handler:  quickTask(i),
			Timeout:  time.Second * 2,
		})
	}

	// 中优先级慢速任务
	for i := 4; i <= 6; i++ {
		scheduler.Submit(&Task{
			ID:       i,
			Name:     fmt.Sprintf("中优先级%d", i),
			Priority: MediumPriority,
			Handler:  slowTask(i),
			Timeout:  time.Second * 2, // 会超时
		})
	}

	// 低优先级失败任务
	for i := 7; i <= 9; i++ {
		scheduler.Submit(&Task{
			ID:       i,
			Name:     fmt.Sprintf("低优先级%d", i),
			Priority: LowPriority,
			Handler:  failTask(i),
			Timeout:  time.Second * 2,
		})
	}

	// 等待一段时间
	time.Sleep(time.Second * 5)

	// 优雅关闭
	scheduler.Shutdown(time.Second * 3)

	// 等待结果收集完成
	resultsWg.Wait()

	// 打印统计
	scheduler.PrintStats()

	fmt.Println("\n==================== 系统特点 ====================")
	fmt.Println("✅ Worker Pool - 固定数量worker处理任务")
	fmt.Println("✅ 任务队列 - 缓冲channel实现队列")
	fmt.Println("✅ 超时控制 - Context管理任务超时")
	fmt.Println("✅ 优雅关闭 - 等待任务完成或超时强制关闭")
	fmt.Println("✅ 统计功能 - 实时统计任务执行情况")
	fmt.Println("✅ 线程安全 - Mutex保护共享数据")
	fmt.Println("\n==================== 可扩展功能 ====================")
	fmt.Println("1. 任务优先级队列（使用heap实现）")
	fmt.Println("2. 任务重试机制")
	fmt.Println("3. 动态调整worker数量")
	fmt.Println("4. 任务依赖管理")
	fmt.Println("5. 持久化任务队列")
	fmt.Println("6. 分布式任务调度")
}
