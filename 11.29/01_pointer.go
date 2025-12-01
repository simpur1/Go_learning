package main

import "fmt"

/*
==================== Go 指针完全指南 ====================

指针是什么？
- 指针是存储变量内存地址的变量
- 通过指针可以间接访问和修改变量的值

Go指针 vs C++指针：
1. Go指针更安全：不支持指针运算
2. Go没有->操作符：统一使用.访问
3. Go可以返回局部变量的指针（逃逸分析）
4. Go的nil vs C++的nullptr
*/

// ==================== 1. 指针基础 ====================

// 演示指针的基本概念
func pointerBasics() {
	fmt.Println("========== 1. 指针基础 ==========")

	// 1.1 声明和初始化
	var x int = 42
	var p *int = &x // p是指向int的指针，存储x的地址

	fmt.Printf("x的值: %d\n", x)
	fmt.Printf("x的地址: %p\n", &x)
	fmt.Printf("p的值（x的地址）: %p\n", p)
	fmt.Printf("p指向的值: %d\n", *p) // 解引用

	// 1.2 通过指针修改值
	*p = 100
	fmt.Printf("修改后x的值: %d\n", x) // x变成了100

	// 1.3 nil指针
	var nilPtr *int
	fmt.Printf("nil指针: %v\n", nilPtr) // <nil>
	// *nilPtr = 10  // ❌ panic: 空指针解引用

	// 1.4 new函数创建指针
	ptr := new(int) // 分配内存，返回指针，初始化为零值
	*ptr = 50
	fmt.Printf("new创建的指针: %v, 值: %d\n", ptr, *ptr)

	fmt.Println()
}

// ==================== 2. 指针作为函数参数 ====================

// 值传递：不会修改原变量
func incrementValue(x int) {
	x++ // 只修改副本
	fmt.Printf("  [函数内] x = %d\n", x)
}

// 指针传递：会修改原变量
func incrementPointer(x *int) {
	*x++ // 修改指针指向的值
	fmt.Printf("  [函数内] *x = %d\n", *x)
}

func pointerAsParameter() {
	fmt.Println("========== 2. 指针作为函数参数 ==========")

	// 值传递
	a := 10
	fmt.Printf("调用前 a = %d\n", a)
	incrementValue(a)
	fmt.Printf("调用后 a = %d (未改变)\n\n", a)

	// 指针传递
	b := 10
	fmt.Printf("调用前 b = %d\n", b)
	incrementPointer(&b)
	fmt.Printf("调用后 b = %d (已改变)\n", b)

	/*
		对比C++：
		C++: void increment(int* x) { (*x)++; }
		Go:  func increment(x *int) { *x++ }
		区别：Go没有->操作符，统一用*解引用
	*/

	fmt.Println()
}

// ==================== 3. 指针与结构体 ====================

type Person struct {
	Name string
	Age  int
}

// 值传递结构体：不会修改原对象，且会拷贝整个结构体
func updatePersonValue(p Person) {
	p.Age = 30
	fmt.Printf("  [函数内] %s 的年龄: %d\n", p.Name, p.Age)
}

// 指针传递结构体：会修改原对象，且只传递指针（8字节）
func updatePersonPointer(p *Person) {
	// Go自动解引用，不需要->
	p.Age = 30 // 等价于 (*p).Age = 30
	fmt.Printf("  [函数内] %s 的年龄: %d\n", p.Name, p.Age)
}

func pointerWithStruct() {
	fmt.Println("========== 3. 指针与结构体 ==========")

	// 3.1 值传递
	person1 := Person{Name: "张三", Age: 25}
	fmt.Printf("调用前: %+v\n", person1)
	updatePersonValue(person1)
	fmt.Printf("调用后: %+v (未改变)\n\n", person1)

	// 3.2 指针传递
	person2 := Person{Name: "李四", Age: 25}
	fmt.Printf("调用前: %+v\n", person2)
	updatePersonPointer(&person2)
	fmt.Printf("调用后: %+v (已改变)\n\n", person2)

	// 3.3 创建结构体指针的方式
	// 方式1：& 取地址
	p1 := &Person{Name: "王五", Age: 28}

	// 方式2：new 函数
	p2 := new(Person)
	p2.Name = "赵六"
	p2.Age = 32

	fmt.Printf("p1: %+v\n", p1)
	fmt.Printf("p2: %+v\n", p2)

	/*
		Go vs C++结构体指针访问：
		C++: person->age = 30;  (指针用->)
		     person.age = 30;   (值用.)
		Go:  person.Age = 30    (指针和值都用.)
		Go自动判断是否需要解引用，更简洁！
	*/

	fmt.Println()
}

// ==================== 4. 何时使用指针 ====================

type SmallStruct struct {
	A int
	B int
}

type LargeStruct struct {
	Data [1000]int // 8000字节
}

func processSmallValue(s SmallStruct) {
	// 小结构体值传递开销小
}

func processLargeValue(s LargeStruct) {
	// 大结构体值传递开销大（拷贝8000字节）
}

func processLargePointer(s *LargeStruct) {
	// 指针传递只传8字节（64位系统）
}

func whenToUsePointer() {
	fmt.Println("========== 4. 何时使用指针 ==========")

	fmt.Println("✅ 应该使用指针的情况：")
	fmt.Println("1. 需要修改原对象")
	fmt.Println("2. 结构体很大（避免拷贝）")
	fmt.Println("3. 需要表示"空"或"未设置"（nil）")
	fmt.Println("4. 实现接口的方法需要修改状态")
	fmt.Println("5. 链表、树等递归数据结构")

	fmt.Println("\n❌ 不应该使用指针的情况：")
	fmt.Println("1. 小型结构体（<= 64字节）")
	fmt.Println("2. 基本类型（int、bool等）")
	fmt.Println("3. 只读操作")
	fmt.Println("4. slice、map、channel（本身是引用类型）")

	// 示例：slice不需要指针
	slice := []int{1, 2, 3}
	modifySlice(slice)
	fmt.Printf("\n修改后的slice: %v (已改变)\n", slice)
	// slice本身就是引用类型，不需要传指针

	fmt.Println()
}

func modifySlice(s []int) {
	s[0] = 100 // 会修改原slice
}

// ==================== 5. 指针常见陷阱 ====================

func pointerPitfalls() {
	fmt.Println("========== 5. 指针常见陷阱 ==========")

	// 陷阱1：循环中创建指针
	fmt.Println("陷阱1：循环中创建指针")
	numbers := []int{1, 2, 3, 4, 5}
	var ptrs []*int

	// ❌ 错误写法
	for _, num := range numbers {
		ptrs = append(ptrs, &num) // num被重用！
	}
	fmt.Print("错误结果: ")
	for _, p := range ptrs {
		fmt.Printf("%d ", *p) // 都是5！
	}
	fmt.Println()

	// ✅ 正确写法1：使用索引
	ptrs = nil
	for i := range numbers {
		ptrs = append(ptrs, &numbers[i])
	}
	fmt.Print("正确结果1: ")
	for _, p := range ptrs {
		fmt.Printf("%d ", *p)
	}
	fmt.Println()

	// ✅ 正确写法2：创建局部变量
	ptrs = nil
	for _, num := range numbers {
		num := num // 创建新变量
		ptrs = append(ptrs, &num)
	}
	fmt.Print("正确结果2: ")
	for _, p := range ptrs {
		fmt.Printf("%d ", *p)
	}
	fmt.Println()

	// 陷阱2：nil指针检查
	fmt.Println("\n陷阱2：nil指针检查")
	var person *Person
	// person.Age = 30  // ❌ panic: nil指针解引用

	// 正确做法：检查nil
	if person != nil {
		person.Age = 30
	} else {
		fmt.Println("person是nil，不能操作")
	}

	fmt.Println()
}

// ==================== 6. Go vs C++指针对比 ====================

func goVsCppPointer() {
	fmt.Println("========== 6. Go vs C++ 指针对比 ==========")

	fmt.Println("相同点：")
	fmt.Println("1. 都使用 & 取地址")
	fmt.Println("2. 都使用 * 解引用")
	fmt.Println("3. 都可以传递指针修改原值")

	fmt.Println("\n不同点：")
	fmt.Println("Go指针特点                    | C++指针特点")
	fmt.Println("------------------------------|-----------------------------")
	fmt.Println("❌ 不支持指针运算              | ✅ 支持（p++、p+1等）")
	fmt.Println("❌ 没有->操作符                | ✅ 有（p->member）")
	fmt.Println("✅ 统一使用.访问               | . 用于值，-> 用于指针")
	fmt.Println("✅ 可返回局部变量指针          | ❌ 悬空指针危险")
	fmt.Println("✅ 自动垃圾回收                | ❌ 需手动delete")
	fmt.Println("✅ nil vs nullptr              | nullptr(C++11)")

	// Go可以安全返回局部变量指针
	p := createPerson()
	fmt.Printf("\n从函数返回的指针: %+v\n", p)
	// Go的逃逸分析会将局部变量分配到堆上，C++这样做会导致悬空指针

	fmt.Println()
}

func createPerson() *Person {
	person := Person{Name: "本地变量", Age: 25}
	return &person // Go中安全，C++中危险！
}

// ==================== 7. 指针实战：链表 ====================

type Node struct {
	Value int
	Next  *Node // 指向下一个节点
}

type LinkedList struct {
	Head *Node
}

// 在链表头部插入
func (list *LinkedList) Insert(value int) {
	newNode := &Node{Value: value, Next: list.Head}
	list.Head = newNode
}

// 遍历链表
func (list *LinkedList) Print() {
	fmt.Print("链表: ")
	current := list.Head
	for current != nil {
		fmt.Printf("%d -> ", current.Value)
		current = current.Next
	}
	fmt.Println("nil")
}

func pointerPractice() {
	fmt.Println("========== 7. 指针实战：链表 ==========")

	list := &LinkedList{}
	list.Insert(3)
	list.Insert(2)
	list.Insert(1)
	list.Print()

	fmt.Println("\n链表必须用指针的原因：")
	fmt.Println("1. Next需要指向下一个节点（递归结构）")
	fmt.Println("2. 插入/删除需要修改节点连接")
	fmt.Println("3. 避免无限拷贝")

	fmt.Println()
}

// ==================== 8. 指针性能对比 ====================

type BigStruct struct {
	Data [10000]int // 80KB
}

func processByValue(b BigStruct) {
	// 拷贝80KB数据
	_ = b.Data[0]
}

func processByPointer(b *BigStruct) {
	// 只传递8字节指针
	_ = b.Data[0]
}

func pointerPerformance() {
	fmt.Println("========== 8. 指针性能对比 ==========")

	big := BigStruct{}

	// 这里只是示例，实际需要benchmark测试
	fmt.Println("值传递：拷贝80KB数据")
	processByValue(big)

	fmt.Println("指针传递：只传递8字节指针")
	processByPointer(&big)

	fmt.Println("\n性能建议：")
	fmt.Println("1. 小结构体（< 64B）：值传递")
	fmt.Println("2. 大结构体（> 64B）：指针传递")
	fmt.Println("3. 需要修改：必须用指针")
	fmt.Println("4. 只读且小：优先值传递")

	fmt.Println()
}

// ==================== 总结 ====================

func main() {
	pointerBasics()        // 指针基础
	pointerAsParameter()   // 指针作为参数
	pointerWithStruct()    // 指针与结构体
	whenToUsePointer()     // 何时使用指针
	pointerPitfalls()      // 常见陷阱
	goVsCppPointer()       // Go vs C++
	pointerPractice()      // 实战：链表
	pointerPerformance()   // 性能对比

	fmt.Println("==================== 指针总结 ====================")
	fmt.Println("1. & 取地址，* 解引用")
	fmt.Println("2. Go指针比C++更安全（无指针运算）")
	fmt.Println("3. Go统一使用.访问（无->）")
	fmt.Println("4. 大结构体、需要修改时用指针")
	fmt.Println("5. 注意nil检查，避免panic")
	fmt.Println("6. 循环中创建指针要小心变量重用")
	fmt.Println("7. slice/map/channel不需要指针")
	fmt.Println("8. Go可以安全返回局部变量指针")
	fmt.Println()
	fmt.Println("🎯 记住：指针用于修改和避免拷贝！")
}
