package main

import "fmt"

// ==================== 闭包 - 超简单理解 ====================

/*
🎯 什么是闭包？
闭包 = 函数 + 它能访问的外部变量

就像一个"带记忆的函数"！
*/

// ==================== 例子1：最简单的理解 ====================

// 普通函数（没有记忆）
func normalAdd(x int) int {
	return x + 5
}

// 闭包函数（有记忆）
func makeAdder(base int) func(int) int {
	// base 这个变量被"记住"了
	return func(x int) int {
		return base + x // 这里用到了外部的base
	}
}

func example1() {
	fmt.Println("========== 例子1：闭包的基本概念 ==========")

	// 普通函数：每次调用都一样
	fmt.Println("普通函数:")
	fmt.Printf("  normalAdd(3) = %d\n", normalAdd(3)) // 8
	fmt.Printf("  normalAdd(7) = %d\n", normalAdd(7)) // 12

	// 闭包：可以"记住"不同的值
	fmt.Println("\n闭包函数:")

	// 创建一个"加5"的函数
	add5 := makeAdder(5)
	fmt.Printf("  add5(3) = %d\n", add5(3)) // 5 + 3 = 8
	fmt.Printf("  add5(7) = %d\n", add5(7)) // 5 + 7 = 12

	// 创建一个"加10"的函数
	add10 := makeAdder(10)
	fmt.Printf("  add10(3) = %d\n", add10(3)) // 10 + 3 = 13
	fmt.Printf("  add10(7) = %d\n", add10(7)) // 10 + 7 = 17

	/*
		理解：
		- add5 "记住"了 base=5
		- add10 "记住"了 base=10
		- 它们是两个不同的函数，各自记住各自的值
	*/

	fmt.Println()
}

// ==================== 例子2：闭包像一个"盒子" ====================

func example2() {
	fmt.Println("========== 例子2：闭包像一个盒子 ==========")

	// makeAdder 就像一个"盒子工厂"
	// 每次调用，都制造一个新盒子

	box1 := makeAdder(100) // 盒子1，里面装着 100
	box2 := makeAdder(200) // 盒子2，里面装着 200

	// 使用盒子1
	fmt.Printf("盒子1(装着100): box1(5) = %d\n", box1(5))   // 100 + 5
	fmt.Printf("盒子1(装着100): box1(10) = %d\n", box1(10)) // 100 + 10

	// 使用盒子2
	fmt.Printf("盒子2(装着200): box2(5) = %d\n", box2(5))   // 200 + 5
	fmt.Printf("盒子2(装着200): box2(10) = %d\n", box2(10)) // 200 + 10

	/*
		可视化：

		box1 = 📦[base=100] + 函数
		box2 = 📦[base=200] + 函数

		每个盒子都有自己的"记忆"
	*/

	fmt.Println()
}

// ==================== 例子3：计数器（最经典的例子）====================

func makeCounter() func() int {
	count := 0 // 这个变量被闭包"记住"了

	return func() int {
		count++ // 每次调用，count增加
		return count
	}
}

func example3() {
	fmt.Println("========== 例子3：计数器 ==========")

	// 创建计数器1
	counter1 := makeCounter()
	fmt.Println("计数器1:")
	fmt.Printf("  第1次调用: %d\n", counter1()) // 1
	fmt.Printf("  第2次调用: %d\n", counter1()) // 2
	fmt.Printf("  第3次调用: %d\n", counter1()) // 3

	// 创建计数器2（独立的）
	counter2 := makeCounter()
	fmt.Println("\n计数器2:")
	fmt.Printf("  第1次调用: %d\n", counter2()) // 1
	fmt.Printf("  第2次调用: %d\n", counter2()) // 2

	// counter1 和 counter2 各自独立计数
	fmt.Println("\n继续使用计数器1:")
	fmt.Printf("  第4次调用: %d\n", counter1()) // 4

	/*
		理解：
		- counter1 记住了自己的 count（现在是4）
		- counter2 记住了自己的 count（现在是2）
		- 它们互不干扰
	*/

	fmt.Println()
}

// ==================== 例子4：生活中的例子 - 银行账户 ====================

// 银行账户（用闭包实现）
func makeAccount(initialBalance int) (deposit func(int), withdraw func(int), getBalance func() int) {
	balance := initialBalance // 私有变量，外部无法直接访问

	// 存款函数
	deposit = func(amount int) {
		balance += amount
		fmt.Printf("  存入 %d 元，余额: %d 元\n", amount, balance)
	}

	// 取款函数
	withdraw = func(amount int) {
		if balance >= amount {
			balance -= amount
			fmt.Printf("  取出 %d 元，余额: %d 元\n", amount, balance)
		} else {
			fmt.Printf("  余额不足！当前余额: %d 元\n", balance)
		}
	}

	// 查询余额函数
	getBalance = func() int {
		return balance
	}

	return
}

func example4() {
	fmt.Println("========== 例子4：银行账户 ==========")

	// 创建账户1，初始余额1000元
	deposit1, withdraw1, getBalance1 := makeAccount(1000)

	fmt.Println("账户1:")
	fmt.Printf("  初始余额: %d 元\n", getBalance1())
	deposit1(500)   // 存入500
	withdraw1(300)  // 取出300
	withdraw1(2000) // 余额不足

	// 创建账户2，初始余额500元
	deposit2, withdraw2, getBalance2 := makeAccount(500)

	fmt.Println("\n账户2:")
	fmt.Printf("  初始余额: %d 元\n", getBalance2())
	deposit2(200)  // 存入200
	withdraw2(100) // 取出100

	// 两个账户互不影响
	fmt.Printf("\n账户1最终余额: %d 元\n", getBalance1())
	fmt.Printf("账户2最终余额: %d 元\n", getBalance2())

	/*
		理解：
		- 每个账户都有自己的 balance（私有变量）
		- balance 被闭包"保护"起来，外部无法直接修改
		- 只能通过 deposit、withdraw 来操作
	*/

	fmt.Println()
}

// ==================== 例子5：对比理解 ====================

func example5() {
	fmt.Println("========== 例子5：有闭包 vs 没闭包 ==========")

	// ❌ 没有闭包：无法保存状态
	var globalCount int = 0
	increment := func() int {
		globalCount++
		return globalCount
	}

	fmt.Println("没有闭包（用全局变量）:")
	fmt.Printf("  调用1: %d\n", increment()) // 1
	fmt.Printf("  调用2: %d\n", increment()) // 2

	// 问题：全局变量可以被任何地方修改
	globalCount = 100                              // 其他代码可能修改
	fmt.Printf("  调用3: %d (被干扰了！)\n", increment()) // 101

	// ✅ 有闭包：状态被保护
	makeProtectedCounter := func() func() int {
		count := 0 // 私有变量，外部无法访问
		return func() int {
			count++
			return count
		}
	}

	fmt.Println("\n有闭包（私有变量）:")
	counter := makeProtectedCounter()
	fmt.Printf("  调用1: %d\n", counter()) // 1
	fmt.Printf("  调用2: %d\n", counter()) // 2
	// count 无法被外部修改，安全！
	fmt.Printf("  调用3: %d (不会被干扰)\n", counter()) // 3

	fmt.Println()
}

// ==================== 例子6：闭包的陷阱（循环变量）====================

func example6() {
	fmt.Println("========== 例子6：闭包的陷阱 ==========")

	// ❌ 错误示范：循环中的闭包陷阱
	fmt.Println("错误的写法:")
	var functions []func()

	for i := 0; i < 3; i++ {
		functions = append(functions, func() {
			fmt.Printf("  i = %d\n", i) // 所有闭包共享同一个i
		})
	}

	for _, f := range functions {
		f() // 都输出 3！因为循环结束后 i=3
	}

	// ✅ 正确写法1：传递参数
	fmt.Println("\n正确写法1（传递参数）:")
	functions = nil

	for i := 0; i < 3; i++ {
		i := i // 创建新变量（Go 1.22+可以省略这行）
		functions = append(functions, func() {
			fmt.Printf("  i = %d\n", i)
		})
	}

	for _, f := range functions {
		f() // 正确输出 0, 1, 2
	}

	// ✅ 正确写法2：立即执行
	fmt.Println("\n正确写法2（立即执行）:")
	functions = nil

	for i := 0; i < 3; i++ {
		functions = append(functions, func(n int) func() {
			return func() {
				fmt.Printf("  i = %d\n", n)
			}
		}(i)) // 立即调用，传入i的值
	}

	for _, f := range functions {
		f() // 正确输出 0, 1, 2
	}

	fmt.Println()
}

// ==================== 可视化理解 ====================

func visualize() {
	fmt.Println("========== 可视化理解闭包 ==========")

	fmt.Println(`
闭包的结构：

┌─────────────────────────────┐
│     makeAdder(5)            │
│                             │
│  ┌───────────────────────┐  │
│  │  外部变量（环境）      │  │
│  │  base = 5   ← 被记住  │  │
│  └───────────────────────┘  │
│                             │
│  ┌───────────────────────┐  │
│  │  返回的函数            │  │
│  │  func(x int) int {    │  │
│  │    return base + x    │  │ ← 可以访问base
│  │  }                    │  │
│  └───────────────────────┘  │
└─────────────────────────────┘
         ↓
    返回的闭包

使用：
add5 := makeAdder(5)
add5(3)  → 访问被记住的base(5) + 3 = 8
`)

	fmt.Println()
}

// ==================== 为什么需要闭包？====================

func whyClosure() {
	fmt.Println("========== 为什么需要闭包？==========")

	fmt.Println("1️⃣  数据封装（私有变量）")
	fmt.Println("   - 变量只能通过特定函数访问")
	fmt.Println("   - 防止被外部随意修改")
	fmt.Println("   - 例：银行账户的余额")

	fmt.Println("\n2️⃣  保持状态")
	fmt.Println("   - 函数可以记住上次的状态")
	fmt.Println("   - 例：计数器记住计数值")

	fmt.Println("\n3️⃣  函数工厂")
	fmt.Println("   - 创建多个类似但参数不同的函数")
	fmt.Println("   - 例：add5, add10, add100")

	fmt.Println("\n4️⃣  延迟执行")
	fmt.Println("   - 捕获当前环境，稍后执行")
	fmt.Println("   - 例：定时器、事件处理")

	fmt.Println()
}

// ==================== 总结 ====================

func main() {
	example1()   // 基本概念
	example2()   // 闭包像盒子
	example3()   // 计数器
	example4()   // 银行账户
	example5()   // 对比理解
	example6()   // 闭包陷阱
	visualize()  // 可视化
	whyClosure() // 为什么需要闭包

	fmt.Println("==================== 总结 ====================")
	fmt.Println()
	fmt.Println("🎯 闭包 = 函数 + 它能访问的外部变量")
	fmt.Println()
	fmt.Println("📝 三个关键点:")
	fmt.Println("   1. 闭包可以\"记住\"外部变量")
	fmt.Println("   2. 每个闭包都有自己独立的环境")
	fmt.Println("   3. 闭包可以保护私有变量")
	fmt.Println()
	fmt.Println("🔥 经典用法:")
	fmt.Println("   - 计数器")
	fmt.Println("   - 账户管理")
	fmt.Println("   - 函数工厂")
	fmt.Println("   - 延迟执行")
	fmt.Println()
	fmt.Println("⚠️  注意陷阱:")
	fmt.Println("   - 循环中创建闭包要小心")
	fmt.Println("   - 避免所有闭包共享同一个变量")
	fmt.Println()
	fmt.Println("💡 记忆口诀:")
	fmt.Println("   闭包像盒子，")
	fmt.Println("   函数装里面，")
	fmt.Println("   变量被记住，")
	fmt.Println("   状态能保存！")
	fmt.Println()

	// 最后一个简单例子
	fmt.Println("==================== 最后一个例子 ====================")

	// 创建一个"乘法器"
	makeMultiplier := func(factor int) func(int) int {
		return func(x int) int {
			return x * factor
		}
	}

	times2 := makeMultiplier(2)
	times5 := makeMultiplier(5)

	fmt.Printf("times2(10) = %d\n", times2(10)) // 20
	fmt.Printf("times5(10) = %d\n", times5(10)) // 50

	fmt.Println("\n理解了吗？闭包就是这么简单！🚀")
}
