package main

import (
	"fmt"
	"unsafe"
)

// ==================== 1. 指针基础回顾 ====================

// 指针的基本概念
func pointerBasics() {
	fmt.Println("==================== 1. 指针基础 ====================")

	// 声明变量
	x := 10
	fmt.Printf("变量x的值: %d\n", x)
	fmt.Printf("变量x的地址: %p\n", &x)

	// 声明指针
	var p *int // 声明一个指向int的指针
	p = &x     // p指向x的地址
	fmt.Printf("指针p的值(x的地址): %p\n", p)
	fmt.Printf("指针p指向的值: %d\n", *p)

	// 通过指针修改值
	*p = 20
	fmt.Printf("通过指针修改后，x的值: %d\n", x)

	// nil指针
	var nilPtr *int
	fmt.Printf("nil指针: %v\n", nilPtr)
	// *nilPtr = 10  // 运行时会panic: invalid memory address

	fmt.Println()
}

// ==================== 2. 指针与结构体 ====================

type User struct {
	ID       int
	Username string
	Email    string
	Age      int
}

// 传值：接收的是副本
func modifyUserByValue(u User) {
	u.Age = 100 // 只修改副本
	fmt.Printf("  [函数内-值传递] Age修改为: %d\n", u.Age)
}

// 传指针：接收的是地址
func modifyUserByPointer(u *User) {
	u.Age = 100 // 通过指针修改原对象
	fmt.Printf("  [函数内-指针传递] Age修改为: %d\n", u.Age)
}

// 返回指针（常见模式）
func createUser(id int, username string) *User {
	// 局部变量的指针可以安全返回（Go会自动逃逸到堆上）
	user := User{
		ID:       id,
		Username: username,
		Email:    username + "@example.com",
		Age:      18,
	}
	return &user // 返回局部变量的指针是安全的！
}

// 指针接收者方法
func (u *User) UpdateEmail(email string) {
	u.Email = email
}

// 值接收者方法
func (u User) GetInfo() string {
	return fmt.Sprintf("User{ID:%d, Name:%s, Age:%d}", u.ID, u.Username, u.Age)
}

func demonstratePointerWithStruct() {
	fmt.Println("==================== 2. 指针与结构体 ====================")

	// 创建结构体
	user1 := User{ID: 1, Username: "zhangsan", Age: 25}
	fmt.Printf("初始user1: %+v\n", user1)

	// 值传递：不修改原对象
	fmt.Println("\n值传递测试:")
	modifyUserByValue(user1)
	fmt.Printf("调用后user1.Age: %d (未改变)\n", user1.Age)

	// 指针传递：修改原对象
	fmt.Println("\n指针传递测试:")
	modifyUserByPointer(&user1)
	fmt.Printf("调用后user1.Age: %d (已改变)\n", user1.Age)

	// 创建结构体指针的三种方式
	fmt.Println("\n创建结构体指针的方式:")

	// 方式1: 先创建变量，再取地址
	user2 := User{ID: 2, Username: "lisi"}
	ptr1 := &user2
	fmt.Printf("方式1: %p -> %+v\n", ptr1, *ptr1)

	// 方式2: 使用new
	ptr2 := new(User)
	ptr2.ID = 3
	ptr2.Username = "wangwu"
	fmt.Printf("方式2: %p -> %+v\n", ptr2, *ptr2)

	// 方式3: 直接获取字面量的地址
	ptr3 := &User{ID: 4, Username: "zhaoliu"}
	fmt.Printf("方式3: %p -> %+v\n", ptr3, *ptr3)

	// 方式4: 从函数返回
	ptr4 := createUser(5, "sunqi")
	fmt.Printf("方式4: %p -> %+v\n", ptr4, *ptr4)

	// 指针的简化访问
	fmt.Println("\n指针访问结构体字段:")
	fmt.Printf("完整写法: (*ptr4).Username = %s\n", (*ptr4).Username)
	fmt.Printf("简化写法: ptr4.Username = %s\n", ptr4.Username) // Go会自动解引用

	fmt.Println()
}

// ==================== 3. 指针与方法 ====================

type Counter struct {
	count int
}

// 值接收者：不会修改原对象
func (c Counter) Increment() {
	c.count++
	fmt.Printf("  [值接收者] count = %d\n", c.count)
}

// 指针接收者：会修改原对象
func (c *Counter) IncrementPtr() {
	c.count++
	fmt.Printf("  [指针接收者] count = %d\n", c.count)
}

// 指针接收者：重置
func (c *Counter) Reset() {
	c.count = 0
}

// 值接收者：获取值
func (c Counter) GetCount() int {
	return c.count
}

// 指针接收者可以接受nil调用（需要处理nil情况）
func (c *Counter) SafeIncrement() {
	if c == nil {
		fmt.Println("  [SafeIncrement] Counter为nil，无法操作")
		return
	}
	c.count++
}

func demonstratePointerWithMethod() {
	fmt.Println("==================== 3. 指针与方法 ====================")

	// 值类型调用
	counter1 := Counter{count: 0}
	fmt.Printf("初始counter1: %+v\n", counter1)

	fmt.Println("\n值类型调用值接收者方法:")
	counter1.Increment()
	fmt.Printf("调用后: %+v (未改变)\n", counter1)

	fmt.Println("\n值类型调用指针接收者方法:")
	counter1.IncrementPtr() // Go会自动转换为 (&counter1).IncrementPtr()
	fmt.Printf("调用后: %+v (已改变)\n", counter1)

	// 指针类型调用
	counter2 := &Counter{count: 10}
	fmt.Printf("\n初始counter2: %+v\n", *counter2)

	fmt.Println("\n指针类型调用值接收者方法:")
	counter2.Increment() // Go会自动转换为 (*counter2).Increment()
	fmt.Printf("调用后: %+v (未改变)\n", *counter2)

	fmt.Println("\n指针类型调用指针接收者方法:")
	counter2.IncrementPtr()
	fmt.Printf("调用后: %+v (已改变)\n", *counter2)

	// nil指针调用
	fmt.Println("\nnil指针调用测试:")
	var nilCounter *Counter
	nilCounter.SafeIncrement() // 不会panic，因为方法内处理了nil

	fmt.Println()
}

// ==================== 4. 指针与切片、Map ====================

func demonstratePointerWithSliceMap() {
	fmt.Println("==================== 4. 指针与切片、Map ====================")

	// 切片本身就是引用类型
	fmt.Println("切片测试（切片本身是引用类型）:")
	slice1 := []int{1, 2, 3}
	fmt.Printf("原始slice: %v\n", slice1)

	// 修改切片元素（不需要指针）
	modifySlice(slice1)
	fmt.Printf("修改后slice: %v (元素已改变)\n", slice1)

	// append可能改变底层数组（需要返回新切片）
	slice2 := appendToSlice(slice1)
	fmt.Printf("append后原slice: %v\n", slice1)
	fmt.Printf("append后新slice: %v\n", slice2)

	// Map也是引用类型
	fmt.Println("\nMap测试（Map本身是引用类型）:")
	m := make(map[string]int)
	m["a"] = 1
	fmt.Printf("原始map: %v\n", m)

	modifyMap(m)
	fmt.Printf("修改后map: %v (已改变)\n", m)

	// 结构体中的切片和Map
	fmt.Println("\n结构体中的切片和Map:")
	type Person struct {
		Name   string
		Scores []int
		Props  map[string]string
	}

	person := Person{
		Name:   "张三",
		Scores: []int{90, 85},
		Props:  map[string]string{"city": "北京"},
	}

	// 即使Person是值传递，切片和Map的修改也会影响原对象
	modifyPerson(person)
	fmt.Printf("修改后: %+v\n", person)

	fmt.Println()
}

func modifySlice(s []int) {
	s[0] = 999 // 修改切片元素
}

func appendToSlice(s []int) []int {
	return append(s, 4, 5) // append可能分配新数组
}

func modifyMap(m map[string]int) {
	m["b"] = 2
}

func modifyPerson(p Person) {
	p.Name = "李四"         // 不会改变（值传递）
	p.Scores[0] = 100     // 会改变（切片引用）
	p.Props["age"] = "18" // 会改变（Map引用）
}

// ==================== 5. 指针的最佳实践 ====================

// 示例：链表节点（必须用指针）
type ListNode struct {
	Value int
	Next  *ListNode // 必须用指针，否则无限递归
}

// 创建链表
func createLinkedList(values []int) *ListNode {
	if len(values) == 0 {
		return nil
	}

	head := &ListNode{Value: values[0]}
	current := head

	for i := 1; i < len(values); i++ {
		current.Next = &ListNode{Value: values[i]}
		current = current.Next
	}

	return head
}

// 遍历链表
func (node *ListNode) Print() {
	current := node
	for current != nil {
		fmt.Printf("%d -> ", current.Value)
		current = current.Next
	}
	fmt.Println("nil")
}

// 示例：工厂模式（返回指针）
type Database struct {
	host     string
	port     int
	username string
	password string
}

func NewDatabase(host string, port int) *Database {
	return &Database{
		host:     host,
		port:     port,
		username: "root",
		password: "123456",
	}
}

func (db *Database) Connect() error {
	fmt.Printf("连接数据库: %s:%d\n", db.host, db.port)
	return nil
}

// 示例：链式调用（必须返回指针）
type QueryBuilder struct {
	table string
	where string
	limit int
}

func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{}
}

func (qb *QueryBuilder) Table(table string) *QueryBuilder {
	qb.table = table
	return qb // 返回自身指针，实现链式调用
}

func (qb *QueryBuilder) Where(where string) *QueryBuilder {
	qb.where = where
	return qb
}

func (qb *QueryBuilder) Limit(limit int) *QueryBuilder {
	qb.limit = limit
	return qb
}

func (qb *QueryBuilder) Build() string {
	return fmt.Sprintf("SELECT * FROM %s WHERE %s LIMIT %d", qb.table, qb.where, qb.limit)
}

func demonstrateBestPractices() {
	fmt.Println("==================== 5. 指针最佳实践 ====================")

	// 1. 链表
	fmt.Println("1. 链表（必须用指针）:")
	list := createLinkedList([]int{1, 2, 3, 4, 5})
	list.Print()

	// 2. 工厂模式
	fmt.Println("\n2. 工厂模式（返回指针）:")
	db := NewDatabase("localhost", 3306)
	db.Connect()

	// 3. 链式调用
	fmt.Println("\n3. 链式调用（返回指针）:")
	query := NewQueryBuilder().
		Table("users").
		Where("age > 18").
		Limit(10).
		Build()
	fmt.Println(query)

	// 4. 大型结构体
	fmt.Println("\n4. 大型结构体优化:")
	type LargeStruct struct {
		data [1000]int
	}

	// 值传递：复制1000个int
	largeByValue := func(ls LargeStruct) {
		fmt.Printf("  值传递，大小: %d bytes\n", unsafe.Sizeof(ls))
	}

	// 指针传递：只复制一个指针
	largeByPointer := func(ls *LargeStruct) {
		fmt.Printf("  指针传递，大小: %d bytes\n", unsafe.Sizeof(ls))
	}

	ls := LargeStruct{}
	largeByValue(ls)
	largeByPointer(&ls)

	// 5. 可选字段
	fmt.Println("\n5. 可选字段（用指针表示nil）:")
	type Config struct {
		Host    string
		Port    int
		Timeout *int // 可选，nil表示使用默认值
	}

	// 没有设置Timeout
	config1 := Config{Host: "localhost", Port: 8080}
	if config1.Timeout == nil {
		fmt.Println("  Timeout未设置，使用默认值30s")
	}

	// 设置了Timeout
	timeout := 60
	config2 := Config{Host: "localhost", Port: 8080, Timeout: &timeout}
	if config2.Timeout != nil {
		fmt.Printf("  Timeout已设置: %ds\n", *config2.Timeout)
	}

	fmt.Println()
}

// ==================== 6. 常见陷阱与错误 ====================

func demonstrateCommonPitfalls() {
	fmt.Println("==================== 6. 常见陷阱 ====================")

	// 陷阱1: 循环中的指针
	fmt.Println("1. 循环中的指针陷阱:")
	users := []User{
		{ID: 1, Username: "user1"},
		{ID: 2, Username: "user2"},
		{ID: 3, Username: "user3"},
	}

	var userPtrs []*User

	// ❌ 错误做法
	fmt.Println("  错误做法（所有指针指向同一个变量）:")
	for _, user := range users {
		userPtrs = append(userPtrs, &user) // user变量在每次迭代被重用！
	}
	for i, ptr := range userPtrs {
		fmt.Printf("    userPtrs[%d]: %+v\n", i, *ptr) // 都是最后一个user
	}

	// ✓ 正确做法1
	fmt.Println("  正确做法1（创建新变量）:")
	userPtrs = nil
	for _, user := range users {
		u := user // 创建新变量
		userPtrs = append(userPtrs, &u)
	}
	for i, ptr := range userPtrs {
		fmt.Printf("    userPtrs[%d]: %+v\n", i, *ptr)
	}

	// ✓ 正确做法2
	fmt.Println("  正确做法2（使用索引）:")
	userPtrs = nil
	for i := range users {
		userPtrs = append(userPtrs, &users[i])
	}
	for i, ptr := range userPtrs {
		fmt.Printf("    userPtrs[%d]: %+v\n", i, *ptr)
	}

	// 陷阱2: nil指针解引用
	fmt.Println("\n2. nil指针解引用:")
	var ptr *int
	fmt.Printf("  ptr的值: %v\n", ptr)
	// fmt.Printf("  *ptr的值: %v\n", *ptr) // panic!

	// 安全的方式
	if ptr != nil {
		fmt.Printf("  *ptr的值: %v\n", *ptr)
	} else {
		fmt.Println("  ptr是nil，不能解引用")
	}

	// 陷阱3: 返回局部变量的指针（Go中是安全的）
	fmt.Println("\n3. 返回局部变量的指针（Go中安全）:")
	getIntPtr := func() *int {
		x := 42
		return &x // 在C++中很危险，在Go中安全（会逃逸到堆）
	}
	p := getIntPtr()
	fmt.Printf("  返回的指针值: %d (安全！)\n", *p)

	fmt.Println()
}

// ==================== 性能对比 ====================

/*
指针 vs 值传递性能对比:

小结构体(< 100 bytes):
  - 值传递: 快（栈分配）
  - 指针传递: 可能慢（间接访问）
  - 建议: 使用值传递

大结构体(> 100 bytes):
  - 值传递: 慢（大量复制）
  - 指针传递: 快（只复制8字节指针）
  - 建议: 使用指针传递

指针大小（64位系统）: 8 bytes
*/

// ==================== 总结 ====================

/*
指针使用原则:

✓ 何时使用指针:
  1. 需要修改参数的值
  2. 结构体很大（避免复制）
  3. 需要表示"空"或"未设置"（nil）
  4. 实现链式调用
  5. 递归数据结构（链表、树）
  6. 接口的实现（某些情况）

✗ 何时不用指针:
  1. 小型结构体或基本类型
  2. 只读操作
  3. 切片、Map、Channel（本身是引用）
  4. 不需要表示nil的场景

⚠️ 注意事项:
  1. 检查nil避免panic
  2. 循环中创建指针要小心
  3. 并发场景注意数据竞争
  4. 指针接收者保持一致性
  5. 返回局部变量指针在Go中是安全的

性能建议:
  - 结构体 < 100 bytes  -> 值传递
  - 结构体 > 100 bytes  -> 指针传递
  - 需要修改           -> 指针传递
  - 只读操作           -> 值传递
*/

// ==================== 主函数 ====================

func main() {
	pointerBasics()
	demonstratePointerWithStruct()
	demonstratePointerWithMethod()
	demonstratePointerWithSliceMap()
	demonstrateBestPractices()
	demonstrateCommonPitfalls()

	fmt.Println("==================== 学习总结 ====================")
	fmt.Println("1. 指针基础:")
	fmt.Println("   - & 取地址")
	fmt.Println("   - * 解引用")
	fmt.Println("   - nil 空指针")

	fmt.Println("\n2. 指针与结构体:")
	fmt.Println("   - 指针传递 vs 值传递")
	fmt.Println("   - Go会自动处理 . 和 ->")
	fmt.Println("   - 返回局部变量指针是安全的")

	fmt.Println("\n3. 指针与方法:")
	fmt.Println("   - 值接收者：不修改原对象")
	fmt.Println("   - 指针接收者：修改原对象")
	fmt.Println("   - Go会自动转换")

	fmt.Println("\n4. 最佳实践:")
	fmt.Println("   - 大结构体用指针")
	fmt.Println("   - 需要修改用指针")
	fmt.Println("   - 可选字段用指针")
	fmt.Println("   - 链式调用返回指针")

	fmt.Println("\n💡 运行代码，观察输出，理解指针的行为")
}
