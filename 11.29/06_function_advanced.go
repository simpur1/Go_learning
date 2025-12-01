package main

import (
	"errors"
	"fmt"
)

/*
==================== Go 函数进阶完全指南 ====================

函数进阶特性：
1. 可变参数
2. 多返回值
3. 命名返回值
4. defer进阶
5. 匿名函数
6. 函数作为值
*/

// ==================== 1. 可变参数 ====================

// 可变参数：接受任意数量的参数
func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

// 混合参数：普通参数 + 可变参数
func greet(prefix string, names ...string) {
	for _, name := range names {
		fmt.Printf("%s %s\n", prefix, name)
	}
}

func variadicParameters() {
	fmt.Println("========== 1. 可变参数 ==========")

	// 调用可变参数函数
	fmt.Println("sum(1, 2, 3) =", sum(1, 2, 3))
	fmt.Println("sum(1, 2, 3, 4, 5) =", sum(1, 2, 3, 4, 5))
	fmt.Println("sum() =", sum()) // 可以不传参数

	// 展开切片
	nums := []int{10, 20, 30}
	fmt.Println("sum(nums...) =", sum(nums...)) // 用...展开

	fmt.Println()
	greet("Hello", "Alice", "Bob", "Charlie")

	fmt.Println("\n可变参数规则：")
	fmt.Println("1. 语法：...Type")
	fmt.Println("2. 必须是最后一个参数")
	fmt.Println("3. 函数内部是切片类型")
	fmt.Println("4. 调用时可以传0个或多个")
	fmt.Println("5. 使用...展开切片")

	fmt.Println()
}

// ==================== 2. 多返回值 ====================

// 返回多个值
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// 返回多个值的实际应用
func minMax(nums ...int) (min, max int) {
	if len(nums) == 0 {
		return 0, 0
	}
	min, max = nums[0], nums[0]
	for _, num := range nums {
		if num < min {
			min = num
		}
		if num > max {
			max = num
		}
	}
	return min, max
}

func multipleReturnValues() {
	fmt.Println("========== 2. 多返回值 ==========")

	// 正常情况
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("错误:", err)
	} else {
		fmt.Println("10 / 2 =", result)
	}

	// 错误情况
	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("10 / 0 错误:", err)
	}

	// 使用_忽略不需要的返回值
	min, max := minMax(3, 1, 4, 1, 5, 9, 2, 6)
	fmt.Printf("\n最小值: %d, 最大值: %d\n", min, max)

	fmt.Println("\n多返回值模式：")
	fmt.Println("1. (result, error) - 最常见")
	fmt.Println("2. (value, ok) - 类型断言、map查找")
	fmt.Println("3. 使用_忽略不需要的值")

	fmt.Println()
}

// ==================== 3. 命名返回值 ====================

// 命名返回值：返回值有名字
func calculate(a, b int) (sum, product int) {
	sum = a + b
	product = a * b
	return // 裸返回
}

// 命名返回值可以在defer中修改
func increment() (result int) {
	defer func() {
		result++ // 修改返回值
	}()
	return 1 // 实际返回2
}

// 命名返回值改进错误处理
func processData(data []int) (result []int, err error) {
	defer func() {
		if r := recover(); r != nil {
			result = nil
			err = fmt.Errorf("panic: %v", r)
		}
	}()

	result = make([]int, len(data))
	for i, v := range data {
		result[i] = v * 2
	}
	return result, nil
}

func namedReturnValues() {
	fmt.Println("========== 3. 命名返回值 ==========")

	s, p := calculate(3, 4)
	fmt.Printf("sum=%d, product=%d\n", s, p)

	// defer修改返回值
	r := increment()
	fmt.Printf("increment() = %d (被defer修改)\n", r)

	// 错误处理
	data := []int{1, 2, 3}
	result, err := processData(data)
	if err != nil {
		fmt.Println("错误:", err)
	} else {
		fmt.Println("处理结果:", result)
	}

	fmt.Println("\n命名返回值优点：")
	fmt.Println("1. 自文档化（返回值含义清晰）")
	fmt.Println("2. 可以在defer中修改")
	fmt.Println("3. 简化错误处理")

	fmt.Println("\n⚠️  注意：")
	fmt.Println("裸返回要谨慎使用，可能降低可读性")

	fmt.Println()
}

// ==================== 4. defer进阶 ====================

// defer执行顺序：LIFO
func deferOrder() {
	fmt.Println("开始")
	defer fmt.Println("defer 1")
	defer fmt.Println("defer 2")
	defer fmt.Println("defer 3")
	fmt.Println("结束")
	// 输出顺序：开始 → 结束 → defer 3 → defer 2 → defer 1
}

// defer捕获参数值
func deferCapture() {
	x := 10
	defer fmt.Println("defer:", x) // 捕获当前值10
	x = 20
	fmt.Println("修改后:", x)
	// defer输出10，不是20
}

// defer用于资源清理
func deferCleanup() {
	fmt.Println("模拟打开文件")
	defer fmt.Println("模拟关闭文件")
	fmt.Println("处理文件...")
}

func deferAdvanced() {
	fmt.Println("========== 4. defer进阶 ==========")

	fmt.Println("1. defer执行顺序（LIFO）：")
	deferOrder()

	fmt.Println("\n2. defer捕获参数值：")
	deferCapture()

	fmt.Println("\n3. defer资源清理：")
	deferCleanup()

	fmt.Println("\ndefer最佳实践：")
	fmt.Println("1. 打开资源后立即defer关闭")
	fmt.Println("2. Lock后立即defer Unlock")
	fmt.Println("3. 注意参数捕获时机")
	fmt.Println("4. defer有小开销，不要在循环中过度使用")

	fmt.Println()
}

// ==================== 5. 匿名函数 ====================

func anonymousFunctions() {
	fmt.Println("========== 5. 匿名函数 ==========")

	// 定义并立即调用
	func() {
		fmt.Println("立即执行的匿名函数")
	}()

	// 赋值给变量
	add := func(a, b int) int {
		return a + b
	}
	fmt.Println("add(3, 4) =", add(3, 4))

	// 作为参数传递
	operate := func(a, b int, op func(int, int) int) int {
		return op(a, b)
	}

	result := operate(10, 5, func(x, y int) int {
		return x * y
	})
	fmt.Println("10 * 5 =", result)

	// 闭包：捕获外部变量
	counter := 0
	increment := func() int {
		counter++
		return counter
	}
	fmt.Println("counter:", increment()) // 1
	fmt.Println("counter:", increment()) // 2
	fmt.Println("counter:", increment()) // 3

	fmt.Println()
}

// ==================== 6. 函数作为值 ====================

type Calculator func(int, int) int

func add(a, b int) int      { return a + b }
func subtract(a, b int) int { return a - b }
func multiply(a, b int) int { return a * b }

// 返回函数
func getOperation(op string) Calculator {
	switch op {
	case "+":
		return add
	case "-":
		return subtract
	case "*":
		return multiply
	default:
		return nil
	}
}

func functionsAsValues() {
	fmt.Println("========== 6. 函数作为值 ==========")

	// 函数作为变量
	var calc Calculator = add
	fmt.Println("10 + 5 =", calc(10, 5))

	// 函数切片
	operations := []Calculator{add, subtract, multiply}
	for i, op := range operations {
		fmt.Printf("操作%d: 10 op 5 = %d\n", i+1, op(10, 5))
	}

	// 函数作为返回值
	addFunc := getOperation("+")
	if addFunc != nil {
		fmt.Println("动态选择加法:", addFunc(7, 3))
	}

	fmt.Println("\n函数作为一等公民：")
	fmt.Println("1. 可以赋值给变量")
	fmt.Println("2. 可以作为参数传递")
	fmt.Println("3. 可以作为返回值")
	fmt.Println("4. 可以存储在数据结构中")

	fmt.Println()
}

// ==================== 7. 函数实战：回调模式 ====================

type Processor func(int) int

func processNumbers(nums []int, processor Processor) []int {
	result := make([]int, len(nums))
	for i, num := range nums {
		result[i] = processor(num)
	}
	return result
}

func callbackPattern() {
	fmt.Println("========== 7. 实战：回调模式 ==========")

	nums := []int{1, 2, 3, 4, 5}

	// 每个数平方
	squares := processNumbers(nums, func(n int) int {
		return n * n
	})
	fmt.Println("平方:", squares)

	// 每个数翻倍
	doubles := processNumbers(nums, func(n int) int {
		return n * 2
	})
	fmt.Println("翻倍:", doubles)

	// 过滤偶数
	evens := []int{}
	for _, num := range nums {
		if num%2 == 0 {
			evens = append(evens, num)
		}
	}
	fmt.Println("偶数:", evens)

	fmt.Println()
}

// ==================== Go vs C++ 函数特性对比 ====================

func goVsCppFunctions() {
	fmt.Println("========== 8. Go vs C++ 函数对比 ==========")

	fmt.Println("Go函数特性                 | C++函数特性")
	fmt.Println("---------------------------|-----------------------")
	fmt.Println("✅ 多返回值                | ❌ 单返回值（需用tuple）")
	fmt.Println("✅ 命名返回值              | ❌ 无")
	fmt.Println("✅ defer延迟执行           | ❌ 无（需RAII）")
	fmt.Println("✅ 可变参数简单            | ✅ 可变参数模板复杂")
	fmt.Println("❌ 无函数重载              | ✅ 函数重载")
	fmt.Println("❌ 无默认参数              | ✅ 默认参数")
	fmt.Println("✅ 闭包简单                | ✅ Lambda表达式")

	fmt.Println()
}

// ==================== 总结 ====================

func main() {
	variadicParameters()   // 可变参数
	multipleReturnValues() // 多返回值
	namedReturnValues()    // 命名返回值
	deferAdvanced()        // defer进阶
	anonymousFunctions()   // 匿名函数
	functionsAsValues()    // 函数作为值
	callbackPattern()      // 回调模式
	goVsCppFunctions()     // 对比C++

	fmt.Println("==================== 函数进阶总结 ====================")
	fmt.Println("1. 可变参数：...Type，必须是最后参数")
	fmt.Println("2. 多返回值：(result, error)模式")
	fmt.Println("3. 命名返回值：自文档化，可在defer中修改")
	fmt.Println("4. defer：LIFO顺序，资源清理")
	fmt.Println("5. 匿名函数：闭包，捕获外部变量")
	fmt.Println("6. 函数是一等公民：可赋值、传递、返回")
	fmt.Println()
	fmt.Println("🎯 记住：Go函数简洁而强大！")
}
