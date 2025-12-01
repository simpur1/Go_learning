package main

import (
	"encoding/json"
	"fmt"
	"unsafe"
)

// ==================== Go 结构体语法完全指南 ====================

// ==================== 1. 结构体定义 ====================

// 基本结构体定义
type Person struct {
	Name string // 字段名 类型
	Age  int
}

// 多个相同类型字段可以写在一行
type Point struct {
	X, Y, Z float64
}

// 空结构体（不占内存）
type Empty struct{}

// 匿名结构体（临时使用）
var config = struct {
	Host string
	Port int
}{
	Host: "localhost",
	Port: 8080,
}

// ==================== 2. 结构体字段 ====================

type Student struct {
	// 导出字段（首字母大写，其他包可访问）
	Name   string
	Age    int
	School string

	// 非导出字段（首字母小写，只在当前包可访问）
	password string
	score    float64

	// 不同类型的字段
	IsActive   bool              // 布尔
	Scores     []int             // 切片
	Props      map[string]string // Map
	BestFriend *Student          // 指针
}

// ==================== 3. 结构体初始化 ====================

func structInitialization() {
	fmt.Println("==================== 结构体初始化 ====================")

	// 方式1: 零值初始化（所有字段为零值）
	var p1 Person
	fmt.Printf("零值初始化: %+v\n", p1) // {Name: Age:0}

	// 方式2: 使用字段名初始化（推荐）
	p2 := Person{
		Name: "张三",
		Age:  25,
	}
	fmt.Printf("字段名初始化: %+v\n", p2)

	// 方式3: 按顺序初始化（不推荐，容易出错）
	p3 := Person{"李四", 30}
	fmt.Printf("顺序初始化: %+v\n", p3)

	// 方式4: 部分字段初始化（未初始化的为零值）
	p4 := Person{Name: "王五"} // Age为0
	fmt.Printf("部分初始化: %+v\n", p4)

	// 方式5: new关键字（返回指针）
	p5 := new(Person)
	p5.Name = "赵六"
	p5.Age = 28
	fmt.Printf("new初始化: %+v\n", p5)

	// 方式6: 取地址符&（返回指针）
	p6 := &Person{
		Name: "孙七",
		Age:  22,
	}
	fmt.Printf("&初始化: %+v\n", p6)

	// 方式7: 匿名结构体
	user := struct {
		ID   int
		Name string
	}{
		ID:   1,
		Name: "匿名用户",
	}
	fmt.Printf("匿名结构体: %+v\n\n", user)
}

// ==================== 4. 字段访问 ====================

func fieldAccess() {
	fmt.Println("==================== 字段访问 ====================")

	// 通过点号访问
	p := Person{Name: "张三", Age: 25}
	fmt.Printf("访问字段: p.Name = %s, p.Age = %d\n", p.Name, p.Age)

	// 修改字段
	p.Name = "李四"
	p.Age = 30
	fmt.Printf("修改后: %+v\n", p)

	// 指针访问（Go会自动解引用）
	ptr := &p
	fmt.Printf("指针访问: ptr.Name = %s\n", ptr.Name)
	// 等价于: (*ptr).Name，但Go允许简写

	// 修改指针指向的值
	ptr.Age = 35
	fmt.Printf("通过指针修改: %+v\n", p)

	fmt.Println()
}

// ==================== 5. 嵌套结构体 ====================

// 命名嵌套
type Address struct {
	Province string
	City     string
	Street   string
}

type PersonWithAddress struct {
	Name    string
	Age     int
	Address Address // 嵌套的结构体
}

// 匿名嵌套（继承效果）
type Employee struct {
	Person     // 匿名字段，继承Person的字段和方法
	EmployeeID string
	Department string
}

func nestedStructs() {
	fmt.Println("==================== 嵌套结构体 ====================")

	// 命名嵌套
	p1 := PersonWithAddress{
		Name: "张三",
		Age:  25,
		Address: Address{
			Province: "广东省",
			City:     "深圳市",
			Street:   "南山区",
		},
	}
	// 访问嵌套字段
	fmt.Printf("城市: %s\n", p1.Address.City)

	// 匿名嵌套
	emp := Employee{
		Person: Person{
			Name: "李四",
			Age:  30,
		},
		EmployeeID: "E001",
		Department: "技术部",
	}
	// 可以直接访问Person的字段（提升）
	fmt.Printf("员工姓名: %s (直接访问)\n", emp.Name)
	fmt.Printf("员工年龄: %d (直接访问)\n", emp.Age)
	// 也可以通过类型名访问
	fmt.Printf("员工姓名: %s (通过类型)\n", emp.Person.Name)

	fmt.Println()
}

// ==================== 6. 结构体方法 ====================

// 为Person定义方法
type PersonMethod struct {
	Name string
	Age  int
}

// 值接收者方法（不修改原结构体）
func (p PersonMethod) GetInfo() string {
	return fmt.Sprintf("%s (%d岁)", p.Name, p.Age)
}

// 值接收者：尝试修改（无效）
func (p PersonMethod) GrowOlder() {
	p.Age++ // 只修改副本
}

// 指针接收者方法（可以修改原结构体）
func (p *PersonMethod) SetAge(age int) {
	p.Age = age
}

// 指针接收者：修改有效
func (p *PersonMethod) Birthday() {
	p.Age++
}

func structMethods() {
	fmt.Println("==================== 结构体方法 ====================")

	p := PersonMethod{Name: "张三", Age: 25}

	// 调用值接收者方法
	info := p.GetInfo()
	fmt.Printf("信息: %s\n", info)

	// 值接收者无法修改原结构体
	p.GrowOlder()
	fmt.Printf("调用GrowOlder后: Age = %d (未改变)\n", p.Age)

	// 指针接收者可以修改
	p.SetAge(30)
	fmt.Printf("调用SetAge后: Age = %d (已改变)\n", p.Age)

	p.Birthday()
	fmt.Printf("调用Birthday后: Age = %d (已改变)\n", p.Age)

	// Go会自动转换：值类型可以调用指针接收者方法
	// p.Birthday() 会被转换为 (&p).Birthday()

	fmt.Println()
}

// ==================== 7. 结构体标签 ====================

type User struct {
	// JSON标签
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email,omitempty"` // omitempty: 空值时忽略
	Password string `json:"-"`               // - : 完全忽略此字段

	// 多个标签
	Age int `json:"age" xml:"age" db:"user_age"`
}

func structTags() {
	fmt.Println("==================== 结构体标签 ====================")

	user := User{
		ID:       1,
		Username: "zhangsan",
		Email:    "zhangsan@example.com",
		Password: "secret123",
		Age:      25,
	}

	// JSON序列化
	jsonData, _ := json.MarshalIndent(user, "", "  ")
	fmt.Println("JSON序列化:")
	fmt.Println(string(jsonData))
	// 注意：Password字段不会出现在JSON中

	// JSON反序列化
	jsonStr := `{"id":2,"username":"lisi","age":30}`
	var user2 User
	json.Unmarshal([]byte(jsonStr), &user2)
	fmt.Printf("\nJSON反序列化: %+v\n\n", user2)
}

// ==================== 8. 结构体比较 ====================

type ComparableStruct struct {
	X int
	Y string
}

type NonComparableStruct struct {
	X int
	Y []int // 切片不可比较
}

func structComparison() {
	fmt.Println("==================== 结构体比较 ====================")

	// 可比较的结构体
	s1 := ComparableStruct{X: 1, Y: "a"}
	s2 := ComparableStruct{X: 1, Y: "a"}
	s3 := ComparableStruct{X: 2, Y: "b"}

	fmt.Printf("s1 == s2: %v\n", s1 == s2) // true
	fmt.Printf("s1 == s3: %v\n", s1 == s3) // false

	// 不可比较的结构体
	// n1 := NonComparableStruct{X: 1, Y: []int{1, 2}}
	// n2 := NonComparableStruct{X: 1, Y: []int{1, 2}}
	// fmt.Println(n1 == n2)  // 编译错误！

	fmt.Println()
}

// ==================== 9. 结构体嵌入接口 ====================

type Speaker interface {
	Speak() string
}

// 结构体中嵌入接口
type Robot struct {
	Name    string
	Speaker Speaker // 嵌入接口
}

type Dog struct{}

func (d Dog) Speak() string {
	return "汪汪汪"
}

type Cat struct{}

func (c Cat) Speak() string {
	return "喵喵喵"
}

func structWithInterface() {
	fmt.Println("==================== 结构体嵌入接口 ====================")

	// 给Robot注入不同的Speaker实现
	robot1 := Robot{
		Name:    "机器狗",
		Speaker: Dog{},
	}
	fmt.Printf("%s说: %s\n", robot1.Name, robot1.Speaker.Speak())

	robot2 := Robot{
		Name:    "机器猫",
		Speaker: Cat{},
	}
	fmt.Printf("%s说: %s\n", robot2.Name, robot2.Speaker.Speak())

	fmt.Println()
}

// ==================== 10. 结构体指针 ====================

func structPointers() {
	fmt.Println("==================== 结构体指针 ====================")

	// 创建结构体指针的方式

	// 方式1: 先创建结构体，再取地址
	p1 := Person{Name: "张三", Age: 25}
	ptr1 := &p1
	fmt.Printf("方式1: %p -> %+v\n", ptr1, *ptr1)

	// 方式2: 使用new
	ptr2 := new(Person)
	ptr2.Name = "李四"
	ptr2.Age = 30
	fmt.Printf("方式2: %p -> %+v\n", ptr2, *ptr2)

	// 方式3: 直接取字面量地址
	ptr3 := &Person{Name: "王五", Age: 28}
	fmt.Printf("方式3: %p -> %+v\n", ptr3, *ptr3)

	// nil指针
	var ptr4 *Person
	fmt.Printf("nil指针: %v\n", ptr4)
	// ptr4.Name = "test"  // 运行时panic

	// 指针修改
	ptr3.Age = 29
	fmt.Printf("修改后: %+v\n", *ptr3)

	fmt.Println()
}

// ==================== 11. 构造函数模式 ====================

type Database struct {
	host     string
	port     int
	username string
	password string
}

// 工厂函数（构造函数）
func NewDatabase(host string, port int) *Database {
	return &Database{
		host:     host,
		port:     port,
		username: "root",
		password: "123456",
	}
}

// 带验证的构造函数
func NewDatabaseWithValidation(host string, port int) (*Database, error) {
	if host == "" {
		return nil, fmt.Errorf("host不能为空")
	}
	if port < 0 || port > 65535 {
		return nil, fmt.Errorf("端口号无效")
	}
	return &Database{
		host: host,
		port: port,
	}, nil
}

func constructorPattern() {
	fmt.Println("==================== 构造函数模式 ====================")

	// 使用工厂函数
	db1 := NewDatabase("localhost", 3306)
	fmt.Printf("数据库1: %+v\n", db1)

	// 带验证的构造函数
	db2, err := NewDatabaseWithValidation("192.168.1.1", 3306)
	if err != nil {
		fmt.Printf("创建失败: %v\n", err)
	} else {
		fmt.Printf("数据库2: %+v\n", db2)
	}

	// 验证失败
	db3, err := NewDatabaseWithValidation("", 3306)
	if err != nil {
		fmt.Printf("创建失败: %v\n", err)
	}

	fmt.Println()
}

// ==================== 12. 结构体与JSON ====================

type Article struct {
	ID      int      `json:"id"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags,omitempty"`
	Author  *Person  `json:"author,omitempty"`
}

func structJSON() {
	fmt.Println("==================== 结构体与JSON ====================")

	article := Article{
		ID:      1,
		Title:   "Go语言入门",
		Content: "这是一篇关于Go语言的文章...",
		Tags:    []string{"go", "教程"},
		Author: &Person{
			Name: "张三",
			Age:  25,
		},
	}

	// 序列化
	jsonData, _ := json.MarshalIndent(article, "", "  ")
	fmt.Println("序列化为JSON:")
	fmt.Println(string(jsonData))

	// 反序列化
	jsonStr := `{
		"id": 2,
		"title": "Python入门",
		"content": "这是一篇关于Python的文章..."
	}`
	var article2 Article
	json.Unmarshal([]byte(jsonStr), &article2)
	fmt.Printf("\n反序列化: %+v\n\n", article2)
}

// ==================== 13. 空结构体的应用 ====================

func emptyStruct() {
	fmt.Println("==================== 空结构体应用 ====================")

	// 空结构体不占内存
	var e Empty
	fmt.Printf("空结构体大小: %d bytes\n", unsafe.Sizeof(e))

	// 用于实现Set
	set := make(map[string]struct{})
	set["apple"] = struct{}{}
	set["banana"] = struct{}{}

	// 检查是否存在
	if _, exists := set["apple"]; exists {
		fmt.Println("apple存在于set中")
	}

	// 用于channel信号
	done := make(chan struct{})
	go func() {
		// 做一些工作
		fmt.Println("工作完成")
		done <- struct{}{} // 发送信号
	}()
	<-done // 等待信号

	fmt.Println()
}

// ==================== 语法总结 ====================

/*
结构体定义语法:
	type 结构体名 struct {
		字段名1 类型1
		字段名2 类型2
		...
	}

初始化语法:
	1. var v 结构体名                    // 零值
	2. v := 结构体名{字段1: 值1, ...}     // 字段名
	3. v := 结构体名{值1, 值2, ...}      // 顺序（不推荐）
	4. v := new(结构体名)                // new
	5. v := &结构体名{...}              // 取地址

字段访问:
	v.字段名                            // 点号访问
	指针.字段名                         // 自动解引用

方法定义:
	func (接收者 类型) 方法名(参数) 返回值 {
		// 方法体
	}

	值接收者: func (v Type) Method()
	指针接收者: func (v *Type) Method()

标签语法:
	字段名 类型 `key1:"value1" key2:"value2"`

	常用标签:
	- json:"name"          : JSON字段名
	- json:"name,omitempty": 空值忽略
	- json:"-"             : 忽略字段
	- xml:"name"           : XML标签
	- db:"column_name"     : 数据库列名

嵌套语法:
	type Outer struct {
		Inner               // 匿名嵌套（继承）
		field Inner         // 命名嵌套
	}

比较:
	- 所有字段可比较 -> 结构体可比较
	- 包含切片/Map/函数 -> 不可比较
*/

// ==================== 常见模式 ====================

/*
1. 构造函数模式:
	func NewType(params) *Type {
		return &Type{...}
	}

2. 选项模式:
	type Option func(*Type)
	func WithField(value) Option {
		return func(t *Type) { t.field = value }
	}

3. Builder模式:
	type Builder struct {...}
	func (b *Builder) Field(v) *Builder {
		b.field = v
		return b
	}
	func (b *Builder) Build() *Type { return ... }

4. 单例模式:
	var instance *Type
	var once sync.Once
	func GetInstance() *Type {
		once.Do(func() {
			instance = &Type{...}
		})
		return instance
	}
*/

// ==================== 注意事项 ====================

/*
1. 导出规则:
   - 首字母大写: 导出（public）
   - 首字母小写: 不导出（private）

2. 零值:
   - 数值类型: 0
   - 字符串: ""
   - 布尔: false
   - 指针/切片/Map/接口: nil

3. 方法接收者选择:
   - 需要修改 -> 指针接收者
   - 大结构体 -> 指针接收者
   - 只读操作 -> 值接收者
   - 一致性: 同一类型最好都用同一种

4. 结构体比较:
   - 所有字段可比较才能用 ==
   - 切片、Map、函数字段不可比较
   - 可以用reflect.DeepEqual

5. 内存对齐:
   - 结构体字段会自动内存对齐
   - 字段顺序影响内存占用
   - 可以用unsafe.Sizeof查看大小
*/

// ==================== 主函数 ====================

func main() {
	structInitialization()
	fieldAccess()
	nestedStructs()
	structMethods()
	structTags()
	structComparison()
	structWithInterface()
	structPointers()
	constructorPattern()
	structJSON()
	emptyStruct()

	fmt.Println("==================== 学习总结 ====================")
	fmt.Println("1. 结构体定义: type Name struct { ... }")
	fmt.Println("2. 初始化: 多种方式，推荐字段名方式")
	fmt.Println("3. 嵌套: 匿名嵌套实现继承效果")
	fmt.Println("4. 方法: 值接收者 vs 指针接收者")
	fmt.Println("5. 标签: JSON、GORM等序列化")
	fmt.Println("6. 指针: 修改、大对象、可选字段")
	fmt.Println("\n💡 现在运行代码，观察每个语法的输出效果！")
}
