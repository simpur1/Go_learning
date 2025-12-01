package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// ==================== 1. 闭包（Closure） ====================

// 闭包：函数 + 引用环境
// 闭包可以访问外部函数的变量

// 简单闭包示例
func simpleClosureExample() {
	fmt.Println("==================== 1. 闭包基础 ====================")

	// 外部变量
	message := "Hello"

	// 闭包函数：捕获外部变量message
	sayHello := func() {
		fmt.Println(message) // 访问外部变量
	}

	sayHello() // 输出: Hello

	// 修改外部变量
	message = "Hi"
	sayHello() // 输出: Hi（闭包看到的是变量引用）

	fmt.Println()
}

// 闭包作为返回值
func makeAdder(x int) func(int) int {
	// 返回一个闭包，这个闭包捕获了变量x
	return func(y int) int {
		return x + y
	}
}

func closureAsReturn() {
	fmt.Println("==================== 2. 闭包作为返回值 ====================")

	// 创建不同的闭包实例
	add5 := makeAdder(5)
	add10 := makeAdder(10)

	fmt.Printf("add5(3) = %d\n", add5(3))   // 5 + 3 = 8
	fmt.Printf("add10(3) = %d\n", add10(3)) // 10 + 3 = 13

	// 每个闭包都有自己的环境
	fmt.Printf("add5(7) = %d\n", add5(7))   // 5 + 7 = 12
	fmt.Printf("add10(7) = %d\n", add10(7)) // 10 + 7 = 17

	fmt.Println()
}

// 闭包实现计数器
func makeCounter() func() int {
	count := 0 // 私有变量，只能通过闭包访问

	return func() int {
		count++
		return count
	}
}

func closureCounter() {
	fmt.Println("==================== 3. 闭包实现计数器 ====================")

	// 创建两个独立的计数器
	counter1 := makeCounter()
	counter2 := makeCounter()

	fmt.Println("counter1:")
	fmt.Printf("  第1次调用: %d\n", counter1())
	fmt.Printf("  第2次调用: %d\n", counter1())
	fmt.Printf("  第3次调用: %d\n", counter1())

	fmt.Println("counter2:")
	fmt.Printf("  第1次调用: %d\n", counter2())
	fmt.Printf("  第2次调用: %d\n", counter2())

	fmt.Println("counter1再次调用:")
	fmt.Printf("  第4次调用: %d\n", counter1())

	fmt.Println()
}

// 闭包实现斐波那契数列生成器
func fibonacci() func() int {
	a, b := 0, 1

	return func() int {
		result := a
		a, b = b, a+b
		return result
	}
}

func closureFibonacci() {
	fmt.Println("==================== 4. 闭包实现斐波那契数列 ====================")

	fib := fibonacci()

	fmt.Print("斐波那契数列前10项: ")
	for i := 0; i < 10; i++ {
		fmt.Printf("%d ", fib())
	}
	fmt.Println("\n")
}

// ==================== 2. 匿名函数 ====================

func anonymousFunctionBasics() {
	fmt.Println("==================== 5. 匿名函数基础 ====================")

	// 1. 定义并立即调用
	func() {
		fmt.Println("1. 立即执行的匿名函数")
	}()

	// 2. 带参数的匿名函数
	func(name string) {
		fmt.Printf("2. Hello, %s!\n", name)
	}("张三")

	// 3. 有返回值的匿名函数
	result := func(a, b int) int {
		return a + b
	}(10, 20)
	fmt.Printf("3. 10 + 20 = %d\n", result)

	// 4. 赋值给变量
	add := func(a, b int) int {
		return a + b
	}
	fmt.Printf("4. add(5, 3) = %d\n", add(5, 3))

	// 5. 多返回值
	divide := func(a, b float64) (float64, error) {
		if b == 0 {
			return 0, fmt.Errorf("除数不能为0")
		}
		return a / b, nil
	}

	if result, err := divide(10, 2); err == nil {
		fmt.Printf("5. 10 / 2 = %.2f\n", result)
	}

	if _, err := divide(10, 0); err != nil {
		fmt.Printf("5. 错误: %v\n", err)
	}

	fmt.Println()
}

// 匿名函数在goroutine中的应用
func anonymousInGoroutine() {
	fmt.Println("==================== 6. 匿名函数与并发 ====================")

	// 创建多个goroutine
	done := make(chan bool)

	for i := 1; i <= 3; i++ {
		// 注意：需要传递参数，否则会捕获循环变量
		go func(id int) {
			fmt.Printf("Goroutine %d 开始执行\n", id)
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("Goroutine %d 执行完成\n", id)

			if id == 3 {
				done <- true
			}
		}(i) // 传递i的副本
	}

	<-done
	fmt.Println()
}

// ==================== 3. 函数作为参数 ====================

// 定义函数类型
type Calculator func(int, int) int

// 接受函数作为参数
func compute(a, b int, op Calculator) int {
	return op(a, b)
}

func functionAsParameter() {
	fmt.Println("==================== 7. 函数作为参数 ====================")

	// 定义不同的操作函数
	add := func(a, b int) int { return a + b }
	sub := func(a, b int) int { return a - b }
	mul := func(a, b int) int { return a * b }
	div := func(a, b int) int {
		if b != 0 {
			return a / b
		}
		return 0
	}

	a, b := 10, 5
	fmt.Printf("%d + %d = %d\n", a, b, compute(a, b, add))
	fmt.Printf("%d - %d = %d\n", a, b, compute(a, b, sub))
	fmt.Printf("%d * %d = %d\n", a, b, compute(a, b, mul))
	fmt.Printf("%d / %d = %d\n", a, b, compute(a, b, div))

	fmt.Println()
}

// 高阶函数：filter
func filter(numbers []int, predicate func(int) bool) []int {
	result := []int{}
	for _, num := range numbers {
		if predicate(num) {
			result = append(result, num)
		}
	}
	return result
}

// 高阶函数：map
func mapInts(numbers []int, mapper func(int) int) []int {
	result := make([]int, len(numbers))
	for i, num := range numbers {
		result[i] = mapper(num)
	}
	return result
}

// 高阶函数：reduce
func reduce(numbers []int, initial int, reducer func(int, int) int) int {
	result := initial
	for _, num := range numbers {
		result = reducer(result, num)
	}
	return result
}

func higherOrderFunctions() {
	fmt.Println("==================== 8. 高阶函数 ====================")

	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Printf("原始数组: %v\n", numbers)

	// Filter: 筛选偶数
	evens := filter(numbers, func(n int) bool {
		return n%2 == 0
	})
	fmt.Printf("偶数: %v\n", evens)

	// Filter: 筛选大于5的数
	greaterThan5 := filter(numbers, func(n int) bool {
		return n > 5
	})
	fmt.Printf("大于5: %v\n", greaterThan5)

	// Map: 每个数乘以2
	doubled := mapInts(numbers, func(n int) int {
		return n * 2
	})
	fmt.Printf("乘以2: %v\n", doubled)

	// Map: 平方
	squared := mapInts(numbers, func(n int) int {
		return n * n
	})
	fmt.Printf("平方: %v\n", squared)

	// Reduce: 求和
	sum := reduce(numbers, 0, func(acc, n int) int {
		return acc + n
	})
	fmt.Printf("求和: %d\n", sum)

	// Reduce: 求积
	product := reduce(numbers, 1, func(acc, n int) int {
		return acc * n
	})
	fmt.Printf("求积: %d\n", product)

	fmt.Println()
}

// ==================== 4. 实战应用 ====================

// 应用1：装饰器模式
type HandlerFunc func(string) string

func logger(handler HandlerFunc) HandlerFunc {
	return func(input string) string {
		fmt.Printf("[LOG] 输入: %s\n", input)
		result := handler(input)
		fmt.Printf("[LOG] 输出: %s\n", result)
		return result
	}
}

func timer(handler HandlerFunc) HandlerFunc {
	return func(input string) string {
		start := time.Now()
		result := handler(input)
		elapsed := time.Since(start)
		fmt.Printf("[TIMER] 耗时: %v\n", elapsed)
		return result
	}
}

func decoratorPattern() {
	fmt.Println("==================== 9. 装饰器模式 ====================")

	// 原始处理函数
	processData := func(data string) string {
		time.Sleep(50 * time.Millisecond) // 模拟处理
		return strings.ToUpper(data)
	}

	// 不使用装饰器
	fmt.Println("1. 不使用装饰器:")
	result1 := processData("hello")
	fmt.Printf("结果: %s\n\n", result1)

	// 使用日志装饰器
	fmt.Println("2. 使用日志装饰器:")
	withLogger := logger(processData)
	result2 := withLogger("hello")
	fmt.Printf("结果: %s\n\n", result2)

	// 使用多个装饰器
	fmt.Println("3. 使用日志+计时装饰器:")
	withLoggerAndTimer := timer(logger(processData))
	result3 := withLoggerAndTimer("hello")
	fmt.Printf("结果: %s\n\n", result3)
}

// 应用2：延迟执行
func deferredExecution() {
	fmt.Println("==================== 10. 延迟执行 ====================")

	tasks := []func(){}

	// 收集任务
	for i := 1; i <= 5; i++ {
		// 创建闭包时传递参数的副本
		taskID := i
		task := func() {
			fmt.Printf("执行任务 %d\n", taskID)
		}
		tasks = append(tasks, task)
	}

	// 延迟执行所有任务
	fmt.Println("开始执行所有任务:")
	for _, task := range tasks {
		task()
	}

	fmt.Println()
}

// 应用3：配置构建器（函数选项模式）
type Server struct {
	host    string
	port    int
	timeout time.Duration
	maxConn int
}

type ServerOption func(*Server)

func WithHost(host string) ServerOption {
	return func(s *Server) {
		s.host = host
	}
}

func WithPort(port int) ServerOption {
	return func(s *Server) {
		s.port = port
	}
}

func WithTimeout(timeout time.Duration) ServerOption {
	return func(s *Server) {
		s.timeout = timeout
	}
}

func WithMaxConn(maxConn int) ServerOption {
	return func(s *Server) {
		s.maxConn = maxConn
	}
}

func NewServer(options ...ServerOption) *Server {
	// 默认配置
	server := &Server{
		host:    "localhost",
		port:    8080,
		timeout: 30 * time.Second,
		maxConn: 100,
	}

	// 应用选项
	for _, option := range options {
		option(server)
	}

	return server
}

func optionsPattern() {
	fmt.Println("==================== 11. 函数选项模式 ====================")

	// 使用默认配置
	server1 := NewServer()
	fmt.Printf("默认配置: %+v\n", server1)

	// 自定义部分配置
	server2 := NewServer(
		WithHost("0.0.0.0"),
		WithPort(3000),
	)
	fmt.Printf("自定义配置1: %+v\n", server2)

	// 自定义所有配置
	server3 := NewServer(
		WithHost("192.168.1.100"),
		WithPort(9090),
		WithTimeout(60*time.Second),
		WithMaxConn(500),
	)
	fmt.Printf("自定义配置2: %+v\n", server3)

	fmt.Println()
}

// 应用4：回调函数
type DataProcessor struct {
	onStart    func()
	onProgress func(int)
	onComplete func()
	onError    func(error)
}

func (dp *DataProcessor) Process(data []int) {
	if dp.onStart != nil {
		dp.onStart()
	}

	total := len(data)
	for i, item := range data {
		// 模拟处理
		time.Sleep(10 * time.Millisecond)

		if item < 0 {
			if dp.onError != nil {
				dp.onError(fmt.Errorf("无效数据: %d", item))
			}
			return
		}

		if dp.onProgress != nil {
			progress := (i + 1) * 100 / total
			dp.onProgress(progress)
		}
	}

	if dp.onComplete != nil {
		dp.onComplete()
	}
}

func callbackPattern() {
	fmt.Println("==================== 12. 回调函数模式 ====================")

	processor := &DataProcessor{
		onStart: func() {
			fmt.Println("开始处理数据...")
		},
		onProgress: func(percent int) {
			fmt.Printf("处理进度: %d%%\n", percent)
		},
		onComplete: func() {
			fmt.Println("数据处理完成!")
		},
		onError: func(err error) {
			fmt.Printf("处理错误: %v\n", err)
		},
	}

	data := []int{1, 2, 3, 4, 5}
	processor.Process(data)

	fmt.Println()
}

// 应用5：排序自定义比较函数
func customSort() {
	fmt.Println("==================== 13. 自定义排序 ====================")

	type Student struct {
		Name  string
		Score int
	}

	students := []Student{
		{"张三", 85},
		{"李四", 92},
		{"王五", 78},
		{"赵六", 95},
		{"孙七", 88},
	}

	fmt.Printf("原始顺序: %+v\n", students)

	// 按分数升序
	sort.Slice(students, func(i, j int) bool {
		return students[i].Score < students[j].Score
	})
	fmt.Printf("分数升序: %+v\n", students)

	// 按分数降序
	sort.Slice(students, func(i, j int) bool {
		return students[i].Score > students[j].Score
	})
	fmt.Printf("分数降序: %+v\n", students)

	// 按姓名排序
	sort.Slice(students, func(i, j int) bool {
		return students[i].Name < students[j].Name
	})
	fmt.Printf("姓名排序: %+v\n", students)

	fmt.Println()
}

// ==================== 常见陷阱 ====================

func commonPitfalls() {
	fmt.Println("==================== 14. 常见陷阱 ====================")

	// 陷阱1: 循环中的闭包
	fmt.Println("1. 循环中的闭包陷阱:")

	// ❌ 错误做法
	funcs := []func(){}
	for i := 0; i < 3; i++ {
		funcs = append(funcs, func() {
			fmt.Printf("  错误: i = %d\n", i) // 所有闭包共享同一个i
		})
	}
	for _, f := range funcs {
		f() // 都输出3
	}

	// ✓ 正确做法1: 传递参数
	funcs = nil
	for i := 0; i < 3; i++ {
		funcs = append(funcs, func(n int) func() {
			return func() {
				fmt.Printf("  正确1: i = %d\n", n)
			}
		}(i))
	}
	for _, f := range funcs {
		f()
	}

	// ✓ 正确做法2: 创建局部变量
	funcs = nil
	for i := 0; i < 3; i++ {
		i := i // 创建新变量
		funcs = append(funcs, func() {
			fmt.Printf("  正确2: i = %d\n", i)
		})
	}
	for _, f := range funcs {
		f()
	}

	fmt.Println()
}

// ==================== 总结 ====================

/*
函数高级特性总结:

1. 闭包 (Closure):
   - 函数 + 外部变量引用
   - 可以保持状态
   - 实现私有变量
   - 常用于计数器、生成器

2. 匿名函数:
   - 没有名字的函数
   - 可以立即执行
   - 可以赋值给变量
   - 常用于goroutine、回调

3. 函数作为参数:
   - 实现高阶函数
   - filter/map/reduce
   - 装饰器模式
   - 回调函数

4. 函数作为返回值:
   - 工厂函数
   - 闭包生成器
   - 函数选项模式
   - 中间件

实战模式:
  ✓ 装饰器: 包装函数添加功能
  ✓ 回调: 异步操作完成通知
  ✓ 选项: 灵活配置对象
  ✓ 高阶: filter/map/reduce
  ✓ 中间件: Web框架常用

常见陷阱:
  ⚠️ 循环中的闭包变量
  ⚠️ goroutine中捕获循环变量
  ⚠️ 闭包引用大对象导致内存泄漏

最佳实践:
  1. 循环中创建闭包要传参或创建新变量
  2. 使用defer确保资源清理
  3. 合理使用闭包避免过度嵌套
  4. 函数类型定义提高可读性
*/

// ==================== 主函数 ====================

func main() {
	// 1. 闭包
	simpleClosureExample()
	closureAsReturn()
	closureCounter()
	closureFibonacci()

	// 2. 匿名函数
	anonymousFunctionBasics()
	anonymousInGoroutine()

	// 3. 函数作为参数
	functionAsParameter()
	higherOrderFunctions()

	// 4. 实战应用
	decoratorPattern()
	deferredExecution()
	optionsPattern()
	callbackPattern()
	customSort()

	// 5. 常见陷阱
	commonPitfalls()

	fmt.Println("==================== 学习总结 ====================")
	fmt.Println("1. 闭包:")
	fmt.Println("   - 捕获外部变量")
	fmt.Println("   - 保持状态")
	fmt.Println("   - 实现封装")

	fmt.Println("\n2. 匿名函数:")
	fmt.Println("   - 定义即用")
	fmt.Println("   - 赋值变量")
	fmt.Println("   - goroutine使用")

	fmt.Println("\n3. 高阶函数:")
	fmt.Println("   - 函数作参数")
	fmt.Println("   - 函数作返回值")
	fmt.Println("   - filter/map/reduce")

	fmt.Println("\n4. 实战模式:")
	fmt.Println("   - 装饰器模式")
	fmt.Println("   - 回调模式")
	fmt.Println("   - 选项模式")
	fmt.Println("   - 中间件模式")

	fmt.Println("\n💡 重点: 理解闭包的本质，掌握函数式编程思想")
}
