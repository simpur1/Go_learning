package main

import (
	"context"
	"fmt"
	"time"
)

/*
==================== Select 超时控制 ====================

超时控制是并发编程中非常重要的模式，用于：
- 防止程序永久阻塞
- 提高系统响应性
- 实现服务降级
- 避免资源耗尽

本文件包含：
1. time.After 实现超时
2. time.NewTimer 可取消超时
3. Context 超时控制
4. 多级超时
5. 超时重试机制
*/

func main() {
	fmt.Println("========== Select 超时控制 ==========\n")

	// 1. time.After 基础超时
	timeAfterTimeout()

	// 2. time.NewTimer 可控超时
	timerTimeout()

	// 3. Context 超时控制
	contextTimeout()

	// 4. 多级超时
	multiLevelTimeout()

	// 5. 超时重试
	timeoutRetry()
}

// ==================== 1. time.After 基础超时 ====================
func timeAfterTimeout() {
	fmt.Println("========== 1. time.After 超时控制 ==========")

	// 示例 1: 操作超时
	fmt.Println("示例 1: 慢操作会超时")
	result := slowOperation(time.Second * 3)
	fmt.Printf("结果: %s\n", result)

	// 示例 2: 快操作不超时
	fmt.Println("\n示例 2: 快操作正常完成")
	result = fastOperation(time.Second * 3)
	fmt.Printf("结果: %s\n", result)

	fmt.Println("\n💡 说明:")
	fmt.Println("   - time.After(d) 返回一个 channel")
	fmt.Println("   - d 时间后会向该 channel 发送当前时间")
	fmt.Println("   - 适合一次性超时控制")
	fmt.Println("   ⚠️  注意: 在循环中使用会内存泄漏\n")
}

// 慢操作（会超时）
func slowOperation(timeout time.Duration) string {
	ch := make(chan string)

	go func() {
		time.Sleep(time.Second * 5) // 模拟耗时操作
		ch <- "操作完成"
	}()

	select {
	case result := <-ch:
		return result
	case <-time.After(timeout):
		return "⏰ 超时！"
	}
}

// 快操作（不会超时）
func fastOperation(timeout time.Duration) string {
	ch := make(chan string)

	go func() {
		time.Sleep(time.Millisecond * 500) // 快速完成
		ch <- "快速完成"
	}()

	select {
	case result := <-ch:
		return result
	case <-time.After(timeout):
		return "⏰ 超时！"
	}
}

// ==================== 2. time.NewTimer 可控超时 ====================
func timerTimeout() {
	fmt.Println("========== 2. time.NewTimer 可控超时 ==========")

	ch := make(chan string)

	// 创建 timer（可以手动停止）
	timer := time.NewTimer(time.Second * 2)
	defer timer.Stop() // 确保释放资源

	// 模拟异步操作
	go func() {
		time.Sleep(time.Millisecond * 500)
		ch <- "操作成功"
	}()

	select {
	case result := <-ch:
		fmt.Printf("✓ 收到结果: %s\n", result)
		// 操作成功，停止 timer
		if !timer.Stop() {
			<-timer.C // 排空 channel
		}
	case <-timer.C:
		fmt.Println("⏰ 超时")
	}

	fmt.Println("\n💡 说明:")
	fmt.Println("   - NewTimer 创建可控制的定时器")
	fmt.Println("   - timer.Stop() 可以取消定时器")
	fmt.Println("   - 适合需要取消的超时场景")
	fmt.Println("   - 必须用 defer timer.Stop() 释放资源")
	fmt.Println("   ✅ 推荐在循环中使用（避免内存泄漏）\n")
}

// ==================== 3. Context 超时控制 ====================
func contextTimeout() {
	fmt.Println("========== 3. Context 超时控制 ==========")

	// 示例 1: WithTimeout
	fmt.Println("示例 1: context.WithTimeout")
	ctx1, cancel1 := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel1()

	result1 := doWorkWithContext(ctx1, time.Millisecond*500)
	fmt.Printf("结果: %s\n", result1)

	// 示例 2: WithDeadline
	fmt.Println("\n示例 2: context.WithDeadline")
	deadline := time.Now().Add(time.Second * 2)
	ctx2, cancel2 := context.WithDeadline(context.Background(), deadline)
	defer cancel2()

	result2 := doWorkWithContext(ctx2, time.Second*3)
	fmt.Printf("结果: %s\n", result2)

	fmt.Println("\n💡 说明:")
	fmt.Println("   - Context 是 Go 官方推荐的超时控制方式")
	fmt.Println("   - WithTimeout: 相对时间")
	fmt.Println("   - WithDeadline: 绝对时间")
	fmt.Println("   - 支持级联取消（父 context 取消，子也取消）")
	fmt.Println("   - 最适合跨函数、跨 goroutine 的超时控制\n")
}

func doWorkWithContext(ctx context.Context, workDuration time.Duration) string {
	ch := make(chan string)

	go func() {
		time.Sleep(workDuration)
		ch <- "工作完成"
	}()

	select {
	case result := <-ch:
		return result
	case <-ctx.Done():
		return fmt.Sprintf("⏰ 超时: %v", ctx.Err())
	}
}

// ==================== 4. 多级超时 ====================
func multiLevelTimeout() {
	fmt.Println("========== 4. 多级超时 ==========")

	// 总超时: 5秒
	totalCtx, totalCancel := context.WithTimeout(context.Background(), time.Second*5)
	defer totalCancel()

	// 步骤 1: 2秒超时
	fmt.Println("步骤 1: 数据库查询（超时2秒）")
	step1Ctx, step1Cancel := context.WithTimeout(totalCtx, time.Second*2)
	defer step1Cancel()

	step1Result := simulateDBQuery(step1Ctx)
	fmt.Printf("  %s\n", step1Result)

	// 步骤 2: 1秒超时
	fmt.Println("\n步骤 2: API 调用（超时1秒）")
	step2Ctx, step2Cancel := context.WithTimeout(totalCtx, time.Second*1)
	defer step2Cancel()

	step2Result := simulateAPICall(step2Ctx)
	fmt.Printf("  %s\n", step2Result)

	fmt.Println("\n💡 说明:")
	fmt.Println("   - 可以为不同步骤设置不同超时")
	fmt.Println("   - 子 context 的超时不能超过父 context")
	fmt.Println("   - 父 context 取消会级联取消所有子 context")
	fmt.Println("   - 适合复杂业务流程的超时控制\n")
}

func simulateDBQuery(ctx context.Context) string {
	ch := make(chan string)

	go func() {
		time.Sleep(time.Millisecond * 500) // 快速完成
		ch <- "✓ 数据库查询成功"
	}()

	select {
	case result := <-ch:
		return result
	case <-ctx.Done():
		return "✗ 数据库查询超时"
	}
}

func simulateAPICall(ctx context.Context) string {
	ch := make(chan string)

	go func() {
		time.Sleep(time.Millisecond * 500) // 快速完成
		ch <- "✓ API 调用成功"
	}()

	select {
	case result := <-ch:
		return result
	case <-ctx.Done():
		return "✗ API 调用超时"
	}
}

// ==================== 5. 超时重试机制 ====================
func timeoutRetry() {
	fmt.Println("========== 5. 超时重试机制 ==========")

	maxRetries := 3
	timeout := time.Second * 2

	for attempt := 1; attempt <= maxRetries; attempt++ {
		fmt.Printf("尝试 %d/%d...\n", attempt, maxRetries)

		// 创建带超时的 context
		ctx, cancel := context.WithTimeout(context.Background(), timeout)

		// 执行操作
		result := unreliableOperation(ctx, attempt)

		cancel() // 立即取消 context

		// 检查结果
		if result == "成功" {
			fmt.Printf("✓ 操作成功！\n")
			break
		}

		fmt.Printf("  %s\n", result)

		// 最后一次尝试失败
		if attempt == maxRetries {
			fmt.Println("\n✗ 所有尝试都失败了")
			break
		}

		// 等待后重试
		retryDelay := time.Millisecond * 500 * time.Duration(attempt)
		fmt.Printf("  等待 %v 后重试...\n\n", retryDelay)
		time.Sleep(retryDelay)
	}

	fmt.Println("\n💡 说明:")
	fmt.Println("   - 超时后可以重试")
	fmt.Println("   - 每次重试创建新的 context")
	fmt.Println("   - 可以使用指数退避策略")
	fmt.Println("   - 限制最大重试次数")
	fmt.Println("   - 适合网络请求等不稳定操作\n")
}

// 模拟不稳定的操作（前两次会失败）
func unreliableOperation(ctx context.Context, attempt int) string {
	ch := make(chan string)

	go func() {
		// 第3次尝试会成功
		if attempt >= 3 {
			time.Sleep(time.Millisecond * 500)
			ch <- "成功"
		} else {
			time.Sleep(time.Second * 3) // 模拟超时
			ch <- "失败"
		}
	}()

	select {
	case result := <-ch:
		return result
	case <-ctx.Done():
		return "⏰ 超时"
	}
}

/*
==================== 核心要点总结 ====================

1. 三种超时实现：

   方法1: time.After
   select {
   case <-ch:
       // 成功
   case <-time.After(timeout):
       // 超时
   }

   方法2: time.NewTimer
   timer := time.NewTimer(timeout)
   defer timer.Stop()
   select {
   case <-ch:
       // 成功
   case <-timer.C:
       // 超时
   }

   方法3: Context（推荐）
   ctx, cancel := context.WithTimeout(ctx, timeout)
   defer cancel()
   select {
   case <-ch:
       // 成功
   case <-ctx.Done():
       // 超时
   }

2. 选择建议：
   - 一次性超时: time.After
   - 可取消超时: time.NewTimer
   - 跨函数超时: Context
   - 生产环境: Context（最推荐）

3. 内存泄漏问题：
   // ❌ 错误：循环中使用 time.After
   for {
       select {
       case <-ch:
       case <-time.After(timeout):  // 每次循环创建新的 timer
       }
   }

   // ✅ 正确：使用 time.NewTimer
   timer := time.NewTimer(timeout)
   defer timer.Stop()
   for {
       select {
       case <-ch:
           timer.Reset(timeout)
       case <-timer.C:
       }
   }

==================== 最佳实践 ====================

✅ Do:
   - 生产环境优先使用 Context
   - 循环中使用 NewTimer 而不是 After
   - 总是 defer timer.Stop() 或 defer cancel()
   - 为不同操作设置合理的超时时间
   - 实现超时重试机制

❌ Don't:
   - 不要在循环中使用 time.After（内存泄漏）
   - 不要忘记停止 timer
   - 不要设置过短的超时（误杀正常请求）
   - 不要设置过长的超时（影响响应性）
   - 不要无限重试

==================== 实际应用 ====================

1. HTTP 请求超时：
   client := &http.Client{Timeout: 10 * time.Second}

2. 数据库查询超时：
   ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
   defer cancel()
   db.QueryContext(ctx, query)

3. gRPC 调用超时：
   ctx, cancel := context.WithTimeout(ctx, time.Second)
   defer cancel()
   client.Call(ctx, req)

4. 任务队列超时：
   select {
   case task := <-taskQueue:
       processTask(task)
   case <-time.After(30 * time.Second):
       // 没有新任务，做清理工作
   }

==================== 下一步学习 ====================

掌握超时控制后，继续学习：
   → 03_select_nonblocking.go (非阻塞操作)
   → 04_select_patterns.go (常用模式)
   → 05_select_practical.go (实战应用)
*/
