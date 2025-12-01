package main

import (
	"context"
	"fmt"
	"time"
)

/*
==================== Context 上下文控制完全指南 ====================

核心概念：
Context是Go中用于控制goroutine生命周期的标准方式

主要用途：
1. 取消信号 - 通知goroutine停止工作
2. 超时控制 - 设置操作的最大执行时间
3. 截止时间 - 设置绝对的结束时间
4. 传递值 - 在调用链中传递请求级别的数据

Context接口：
- Deadline() (deadline time.Time, ok bool)  - 返回截止时间
- Done() <-chan struct{}                    - 返回取消通道
- Err() error                               - 返回取消原因
- Value(key interface{}) interface{}        - 获取存储的值
*/

// ==================== 1. Context 基础 ====================

func contextBasic() {
	fmt.Println("========== 1. Context 基础 ==========")

	// 创建根Context
	ctx := context.Background()
	fmt.Printf("根Context: %v\n", ctx)

	// context.TODO() - 不确定用哪个时使用
	ctx2 := context.TODO()
	fmt.Printf("TODO Context: %v\n", ctx2)

	fmt.Println("\nContext层次结构：")
	fmt.Println("Background/TODO (根)")
	fmt.Println("  ├── WithCancel (可取消)")
	fmt.Println("  ├── WithTimeout (超时)")
	fmt.Println("  ├── WithDeadline (截止时间)")
	fmt.Println("  └── WithValue (传值)")

	fmt.Println()
}

// ==================== 2. WithCancel - 手动取消 ====================

func withCancelDemo() {
	fmt.Println("========== 2. WithCancel - 手动取消 ==========")

	// 创建可取消的Context
	ctx, cancel := context.WithCancel(context.Background())
	//context.WithCancel(context.Background())可以返回两个东西(newCtx, cancelFunc)
	defer cancel() // 确保资源释放

	// 启动工作goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("工作goroutine收到取消信号，退出")
				return
			default:
				fmt.Println("工作中...")
				time.Sleep(time.Millisecond * 300)
			}
		}
	}()

	// 主goroutine工作2秒后取消
	time.Sleep(time.Second * 2)
	fmt.Println("主goroutine发送取消信号")
	cancel() // 调用cancel函数，关闭Done()通道

	time.Sleep(time.Millisecond * 500) // 等待goroutine退出
	fmt.Println()
}

// ==================== 3. WithTimeout - 超时控制 ====================

func withTimeoutDemo() {
	fmt.Println("========== 3. WithTimeout - 超时控制 ==========")

	// 创建1秒超时的Context
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*1)
	defer cancel()

	// 模拟一个耗时操作
	go func() {
		select {
		case <-time.After(time.Second * 2):
			// 这个分支永远不会执行，因为Context会先超时
			fmt.Println("操作完成")
		case <-ctx.Done():
			fmt.Println("操作超时:", ctx.Err())
		}
	}()

	// 等待Context完成
	<-ctx.Done()
	fmt.Println("主goroutine检测到超时:", ctx.Err())

	fmt.Println()
}

// ==================== 4. WithDeadline - 截止时间 ====================

func withDeadlineDemo() {
	fmt.Println("========== 4. WithDeadline - 截止时间 ==========")

	// 设置绝对截止时间：当前时间+2秒
	deadline := time.Now().Add(time.Second * 2)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	fmt.Printf("当前时间: %v\n", time.Now().Format("15:04:05"))
	fmt.Printf("截止时间: %v\n", deadline.Format("15:04:05"))

	// 检查截止时间
	if d, ok := ctx.Deadline(); ok {
		fmt.Printf("剩余时间: %v\n", time.Until(d))
	}

	// 等待截止
	<-ctx.Done()
	fmt.Printf("到达截止时间: %v\n", time.Now().Format("15:04:05"))
	fmt.Println("错误:", ctx.Err())

	fmt.Println()
}

// ==================== 5. WithValue - 传递值 ====================

type contextKey string

const (
	userIDKey contextKey = "userID"
	roleKey   contextKey = "role"
)

func withValueDemo() {
	fmt.Println("========== 5. WithValue - 传递值 ==========")

	// 创建携带值的Context
	ctx := context.Background()
	ctx = context.WithValue(ctx, userIDKey, "user123")
	ctx = context.WithValue(ctx, roleKey, "admin")

	// 模拟调用链
	handleRequest(ctx)

	fmt.Println("\n⚠️  注意事项：")
	fmt.Println("1. WithValue用于请求级别的数据，不是全局配置")
	fmt.Println("2. key应该是不导出的类型，避免冲突")
	fmt.Println("3. value应该是不可变的，避免竞态")
	fmt.Println("4. 不要滥用，优先考虑显式参数传递")

	fmt.Println()
}

func handleRequest(ctx context.Context) {
	userID := ctx.Value(userIDKey)
	role := ctx.Value(roleKey)

	fmt.Printf("处理请求 - UserID: %v, Role: %v\n", userID, role)

	// 继续传递Context
	processData(ctx)
}

func processData(ctx context.Context) {
	userID := ctx.Value(userIDKey)
	fmt.Printf("处理数据 - UserID: %v\n", userID)
}

// ==================== 6. 实战：HTTP请求超时 ====================

func simulateHTTPRequest(ctx context.Context, url string) error {
	fmt.Printf("开始请求: %s\n", url)

	// 模拟网络请求（2秒）
	select {
	case <-time.After(time.Second * 2):
		fmt.Println("请求成功")
		return nil
	case <-ctx.Done():
		fmt.Println("请求被取消:", ctx.Err())
		return ctx.Err()
	}
}

func httpTimeoutDemo() {
	fmt.Println("========== 6. 实战：HTTP请求超时 ==========")

	// 场景1：请求在超时前完成
	fmt.Println("场景1：超时时间3秒，请求2秒完成")
	ctx1, cancel1 := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel1()

	err1 := simulateHTTPRequest(ctx1, "https://api.example.com/data")
	if err1 != nil {
		fmt.Println("错误:", err1)
	}

	fmt.Println("\n场景2：请求超时")
	fmt.Println("超时时间1秒，请求2秒完成")
	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second*1)
	defer cancel2()

	err2 := simulateHTTPRequest(ctx2, "https://api.example.com/slow")
	if err2 != nil {
		fmt.Println("错误:", err2)
	}

	fmt.Println()
}

// ==================== 7. 实战：数据库查询超时 ====================

func queryDatabase(ctx context.Context, query string) ([]string, error) {
	// 模拟数据库查询
	result := make(chan []string, 1)
	errChan := make(chan error, 1)

	go func() {
		// 模拟查询耗时
		time.Sleep(time.Second * 2)

		// 检查Context是否已取消
		select {
		case <-ctx.Done():
			errChan <- ctx.Err()
			return
		default:
			result <- []string{"数据1", "数据2", "数据3"}
		}
	}()

	// 等待结果或Context取消
	select {
	case data := <-result:
		return data, nil
	case err := <-errChan:
		return nil, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func databaseTimeoutDemo() {
	fmt.Println("========== 7. 实战：数据库查询超时 ==========")

	// 设置3秒超时
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	fmt.Println("开始查询数据库...")
	data, err := queryDatabase(ctx, "SELECT * FROM users")
	if err != nil {
		fmt.Println("查询失败:", err)
	} else {
		fmt.Println("查询成功:", data)
	}

	fmt.Println()
}

// ==================== 8. 实战：并发任务控制 ====================

func worker(ctx context.Context, id int, jobs <-chan int, results chan<- int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d 收到取消信号，退出\n", id)
			return
		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("Worker %d 任务通道关闭，退出\n", id)
				return
			}
			fmt.Printf("Worker %d 处理任务 %d\n", id, job)
			time.Sleep(time.Millisecond * 500)
			results <- job * 2
		}
	}
}

func concurrentTasksDemo() {
	fmt.Println("========== 8. 实战：并发任务控制 ==========")

	// 创建可取消的Context
	ctx, cancel := context.WithCancel(context.Background())

	jobs := make(chan int, 10)
	results := make(chan int, 10)

	// 启动3个worker
	for w := 1; w <= 3; w++ {
		go worker(ctx, w, jobs, results)
	}

	// 发送5个任务
	go func() {
		for j := 1; j <= 5; j++ {
			jobs <- j
		}
		close(jobs)
	}()

	// 收集3个结果后取消
	for i := 0; i < 3; i++ {
		result := <-results
		fmt.Printf("收到结果: %d\n", result)
	}

	fmt.Println("取消剩余任务...")
	cancel() // 取消所有worker

	time.Sleep(time.Second * 1) // 等待worker退出
	fmt.Println()
}

// ==================== 9. Context 最佳实践 ====================

func contextBestPractices() {
	fmt.Println("========== 9. Context 最佳实践 ==========")

	fmt.Println("✅ DO（推荐做法）：")
	fmt.Println("1. Context作为函数的第一个参数，命名为ctx")
	fmt.Println("   func DoSomething(ctx context.Context, arg string) error")
	fmt.Println()
	fmt.Println("2. 不要存储Context，每次调用时传递")
	fmt.Println("   type Handler struct {}")
	fmt.Println("   func (h *Handler) Handle(ctx context.Context)")
	fmt.Println()
	fmt.Println("3. 使用defer cancel()确保资源释放")
	fmt.Println("   ctx, cancel := context.WithTimeout(...)")
	fmt.Println("   defer cancel()")
	fmt.Println()
	fmt.Println("4. WithValue的key使用自定义类型")
	fmt.Println("   type contextKey string")
	fmt.Println("   const userIDKey contextKey = \"userID\"")
	fmt.Println()

	fmt.Println("❌ DON'T（不推荐做法）：")
	fmt.Println("1. 不要将Context存储在结构体中")
	fmt.Println("2. 不要传递nil Context，使用context.TODO()")
	fmt.Println("3. 不要用WithValue传递可选参数")
	fmt.Println("4. 不要忽略cancel函数")
	fmt.Println()
}

// ==================== 10. Context 传播示例 ====================

func level1(ctx context.Context) {
	fmt.Println("Level 1: 开始")

	// 创建子Context，超时2秒
	ctx, cancel := context.WithTimeout(ctx, time.Second*2)
	defer cancel()

	level2(ctx)
	fmt.Println("Level 1: 结束")
}

func level2(ctx context.Context) {
	fmt.Println("Level 2: 开始")
	level3(ctx)
	fmt.Println("Level 2: 结束")
}

func level3(ctx context.Context) {
	fmt.Println("Level 3: 开始工作")

	select {
	case <-time.After(time.Second * 3):
		fmt.Println("Level 3: 工作完成")
	case <-ctx.Done():
		fmt.Println("Level 3: 被上层Context取消:", ctx.Err())
	}

	fmt.Println("Level 3: 结束")
}

func contextPropagationDemo() {
	fmt.Println("========== 10. Context 传播示例 ==========")

	ctx := context.Background()
	level1(ctx)

	fmt.Println("\nContext传播规则：")
	fmt.Println("1. 父Context取消，所有子Context都会取消")
	fmt.Println("2. 子Context取消，不影响父Context")
	fmt.Println("3. 超时/截止时间会自动传播")

	fmt.Println()
}

// ==================== 11. 总结 ====================

func main() {
	contextBasic()           // Context基础
	withCancelDemo()         // 手动取消
	withTimeoutDemo()        // 超时控制
	withDeadlineDemo()       // 截止时间
	withValueDemo()          // 传递值
	httpTimeoutDemo()        // HTTP超时
	databaseTimeoutDemo()    // 数据库超时
	concurrentTasksDemo()    // 并发任务控制
	contextBestPractices()   // 最佳实践
	contextPropagationDemo() // Context传播

	fmt.Println("==================== Context总结 ====================")
	fmt.Println("1. Context类型：")
	fmt.Println("   - Background/TODO - 根Context")
	fmt.Println("   - WithCancel     - 手动取消")
	fmt.Println("   - WithTimeout    - 超时控制")
	fmt.Println("   - WithDeadline   - 截止时间")
	fmt.Println("   - WithValue      - 传递值")
	fmt.Println()
	fmt.Println("2. 核心方法：")
	fmt.Println("   - Done()     返回取消通道")
	fmt.Println("   - Err()      返回取消原因")
	fmt.Println("   - Deadline() 返回截止时间")
	fmt.Println("   - Value()    获取存储的值")
	fmt.Println()
	fmt.Println("3. 常见模式：")
	fmt.Println("   select {")
	fmt.Println("   case <-ctx.Done():")
	fmt.Println("       // 处理取消")
	fmt.Println("   case result := <-ch:")
	fmt.Println("       // 处理结果")
	fmt.Println("   }")
	fmt.Println()
	fmt.Println("🎯 记住：Context控制生命周期，超时和取消的标准方式！")
}
