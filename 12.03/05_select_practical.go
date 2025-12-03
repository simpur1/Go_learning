package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

/*
==================== Select 实战应用 ====================

综合运用 Select 的各种模式，实现真实场景的并发程序。

本文件包含：
1. 并发请求处理器
2. 任务调度器
3. 限流器（Rate Limiter）
*/

func main() {
	fmt.Println("========== Select 实战应用 ==========\n")

	// 1. 并发请求处理器
	concurrentRequestHandler()

	// 2. 任务调度器
	taskScheduler()

	// 3. 限流器
	rateLimiter()
}

// ==================== 1. 并发请求处理器 ====================
func concurrentRequestHandler() {
	fmt.Println("========== 1. 并发请求处理器 ==========")

	// 模拟：处理多个并发请求，返回最快的结果
	request := "查询用户信息"

	// 调用多个数据源（镜像站点、缓存、数据库）
	source1 := querySource("主数据库", request, time.Millisecond*800)
	source2 := querySource("缓存服务", request, time.Millisecond*300)
	source3 := querySource("备份数据库", request, time.Millisecond*1200)

	// 创建超时 context
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()

	fmt.Println("发送请求到 3 个数据源，等待最快的响应...")

	// 等待第一个成功的响应
	select {
	case result := <-source1:
		fmt.Printf("✓ 收到响应: %s\n", result)
	case result := <-source2:
		fmt.Printf("✓ 收到响应: %s\n", result)
	case result := <-source3:
		fmt.Printf("✓ 收到响应: %s\n", result)
	case <-ctx.Done():
		fmt.Println("✗ 所有请求超时")
	}

	fmt.Println("\n💡 说明:")
	fmt.Println("   - 同时查询多个数据源")
	fmt.Println("   - 返回最快的结果（提高响应速度）")
	fmt.Println("   - 超时保护")
	fmt.Println("   - 其他请求会被取消（context）\n")
}

// 查询数据源
func querySource(name, query string, delay time.Duration) <-chan string {
	ch := make(chan string, 1)

	go func() {
		time.Sleep(delay)
		ch <- fmt.Sprintf("[%s] %s 的结果", name, query)
	}()

	return ch
}

// ==================== 2. 任务调度器 ====================
func taskScheduler() {
	fmt.Println("========== 2. 任务调度器 ==========")

	// 创建任务队列
	highPriority := make(chan Task, 5)
	normalPriority := make(chan Task, 10)
	lowPriority := make(chan Task, 20)

	// 添加一些任务
	highPriority <- Task{ID: 1, Type: "紧急", Name: "系统告警"}
	normalPriority <- Task{ID: 2, Type: "普通", Name: "用户请求"}
	normalPriority <- Task{ID: 3, Type: "普通", Name: "数据同步"}
	lowPriority <- Task{ID: 4, Type: "低优", Name: "日志清理"}
	highPriority <- Task{ID: 5, Type: "紧急", Name: "支付异常"}

	// 启动调度器
	scheduler := NewScheduler(highPriority, normalPriority, lowPriority)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	fmt.Println("启动任务调度器（优先处理高优先级）:")
	scheduler.Start(ctx)

	fmt.Println("\n💡 说明:")
	fmt.Println("   - 三级任务队列")
	fmt.Println("   - 优先处理高优先级任务")
	fmt.Println("   - 定期检查健康状态")
	fmt.Println("   - 优雅退出机制\n")
}

// 任务结构
type Task struct {
	ID   int
	Type string
	Name string
}

// 调度器
type Scheduler struct {
	highPriority   <-chan Task
	normalPriority <-chan Task
	lowPriority    <-chan Task
}

func NewScheduler(high, normal, low <-chan Task) *Scheduler {
	return &Scheduler{
		highPriority:   high,
		normalPriority: normal,
		lowPriority:    low,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Second * 1)
	defer ticker.Stop()

	processed := 0

	for {
		select {
		// 最高优先级
		case task := <-s.highPriority:
			processed++
			fmt.Printf("  [%d] ⭐ 处理 [%s] 任务: %s\n", processed, task.Type, task.Name)
			time.Sleep(time.Millisecond * 200) // 模拟处理

		// 中等优先级
		case task := <-s.normalPriority:
			// 先检查是否有高优先级任务
			select {
			case highTask := <-s.highPriority:
				processed++
				fmt.Printf("  [%d] ⭐ 处理 [%s] 任务: %s (插队)\n", processed, highTask.Type, highTask.Name)
				time.Sleep(time.Millisecond * 200)
				continue
			default:
				// 没有高优先级，处理普通任务
			}

			processed++
			fmt.Printf("  [%d] 📄 处理 [%s] 任务: %s\n", processed, task.Type, task.Name)
			time.Sleep(time.Millisecond * 300)

		// 低优先级
		case task := <-s.lowPriority:
			// 先检查是否有更高优先级任务
			select {
			case highTask := <-s.highPriority:
				processed++
				fmt.Printf("  [%d] ⭐ 处理 [%s] 任务: %s (插队)\n", processed, highTask.Type, highTask.Name)
				continue
			default:
			}

			select {
			case normalTask := <-s.normalPriority:
				processed++
				fmt.Printf("  [%d] 📄 处理 [%s] 任务: %s (插队)\n", processed, normalTask.Type, normalTask.Name)
				continue
			default:
			}

			processed++
			fmt.Printf("  [%d] 📌 处理 [%s] 任务: %s\n", processed, task.Type, task.Name)
			time.Sleep(time.Millisecond * 400)

		// 健康检查
		case <-ticker.C:
			fmt.Println("  💓 调度器健康检查")

		// 退出信号
		case <-ctx.Done():
			fmt.Printf("\n  停止调度器（已处理 %d 个任务）\n", processed)
			return
		}
	}
}

// ==================== 3. 限流器 ====================
func rateLimiter() {
	fmt.Println("========== 3. 限流器（Rate Limiter）==========")

	// 创建限流器：每秒最多 2 个请求
	limiter := time.NewTicker(time.Millisecond * 500) // 500ms = 2 req/s
	defer limiter.Stop()

	// 突发容量：最多允许 3 个请求立即执行
	burstLimiter := make(chan struct{}, 3)
	for i := 0; i < 3; i++ {
		burstLimiter <- struct{}{}
	}

	// 持续补充令牌
	go func() {
		for range limiter.C {
			select {
			case burstLimiter <- struct{}{}:
			default:
				// 令牌桶已满
			}
		}
	}()

	// 模拟 10 个并发请求
	fmt.Println("模拟 10 个并发请求（限流：2 req/s，突发：3）:")

	for i := 1; i <= 10; i++ {
		go func(id int) {
			// 获取令牌（限流）
			<-burstLimiter

			// 执行请求
			start := time.Now()
			result := makeRequest(id)
			duration := time.Since(start)

			fmt.Printf("  请求 %d: %s (耗时: %v)\n", id, result, duration.Round(time.Millisecond*10))
		}(i)
	}

	// 等待所有请求完成
	time.Sleep(time.Second * 6)

	fmt.Println("\n💡 说明:")
	fmt.Println("   - 令牌桶算法")
	fmt.Println("   - 限制每秒请求数")
	fmt.Println("   - 支持突发流量")
	fmt.Println("   - 防止系统过载\n")
}

// 模拟请求
func makeRequest(id int) string {
	// 模拟请求耗时
	time.Sleep(time.Millisecond * time.Duration(rand.Intn(100)+50))
	return fmt.Sprintf("完成")
}

/*
==================== 实战总结 ====================

1. 并发请求处理器：

   核心思路：
   - 同时向多个数据源发请求
   - 使用 select 等待第一个响应
   - 超时保护
   - 取消未完成的请求

   适用场景：
   - 微服务调用
   - 数据库主从切换
   - CDN 加速
   - 容错处理

2. 任务调度器：

   核心思路：
   - 多级优先级队列
   - 嵌套 select 实现优先级
   - 定期健康检查
   - 优雅退出

   适用场景：
   - 任务队列
   - 消息处理
   - 事件调度
   - 后台任务

3. 限流器：

   核心思路：
   - 令牌桶算法
   - 控制请求速率
   - 支持突发流量
   - 防止系统过载

   适用场景：
   - API 限流
   - 流量控制
   - 资源保护
   - 防止 DDOS

==================== 设计模式 ====================

1. 快速返回模式：
   select {
   case result := <-source1:
       return result
   case result := <-source2:
       return result
   case <-timeout:
       return error
   }

2. 优先级模式：
   select {
   case high := <-highChan:
       process(high)
   default:
       select {
       case low := <-lowChan:
           process(low)
       default:
       }
   }

3. 限流模式：
   limiter := time.NewTicker(rate)
   select {
   case <-limiter.C:
       // 允许执行
   case <-timeout:
       // 超时
   }

==================== 最佳实践 ====================

✅ 架构设计：
   - 合理划分优先级
   - 设置合适的超时时间
   - 提供降级方案
   - 监控和日志

✅ 性能优化：
   - 使用缓冲 channel
   - 避免 goroutine 泄漏
   - 及时释放资源
   - 使用对象池

✅ 错误处理：
   - 超时处理
   - 重试机制
   - 熔断降级
   - 错误日志

==================== 生产环境建议 ====================

1. 监控指标：
   - 请求成功率
   - 响应时间
   - 队列长度
   - goroutine 数量

2. 配置参数：
   - 超时时间可配置
   - 限流阈值可调整
   - 优先级权重可设置
   - 队列容量可扩展

3. 故障恢复：
   - 重试机制
   - 降级策略
   - 熔断保护
   - 优雅重启

==================== 扩展阅读 ====================

掌握这些实战案例后，可以进一步学习：

1. 高级并发模式：
   - Pipeline 流水线
   - Fan-out/Fan-in
   - 工作池
   - 信号量

2. 生产级工具：
   - golang.org/x/time/rate (官方限流器)
   - context 包的高级用法
   - sync 包的并发原语
   - errgroup 错误处理

3. 性能优化：
   - pprof 性能分析
   - 减少内存分配
   - 减少 goroutine 切换
   - 使用对象池

==================== 总结 ====================

Select 是 Go 并发编程的核心工具：

✅ 掌握的技能：
   - 基础语法和特性
   - 超时控制
   - 非阻塞操作
   - 常用模式
   - 实战应用

✅ 实际价值：
   - 提高系统响应性
   - 实现流量控制
   - 优雅处理并发
   - 构建健壮系统

继续实践和探索，你会越来越熟练地使用 Select！🚀
*/
