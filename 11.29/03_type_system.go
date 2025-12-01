package main

import "fmt"

/*
==================== Go 类型系统完全指南 ====================

类型系统包括：
1. 类型定义（type definition）
2. 类型别名（type alias）
3. 类型转换（type conversion）
4. 类型断言（type assertion）
5. 类型开关（type switch）
*/

// ==================== 1. 类型定义 vs 类型别名 ====================

// 类型定义：创建新类型
type Celsius float64    // 摄氏度
type Fahrenheit float64 // 华氏度

// 类型别名：完全相同的类型（Go 1.9+）
type MyString = string // MyString和string完全相同

func typeDefinitionVsAlias() {
	fmt.Println("========== 1. 类型定义 vs 类型别名 ==========")

	// 类型定义：新类型
	var c Celsius = 25.0
	var f Fahrenheit = 77.0

	// c = f // ❌ 错误！Celsius和Fahrenheit是不同类型
	c = Celsius(f) // ✅ 需要显式转换
	fmt.Printf("转换后: %v°C\n", c)

	// 类型别名：完全相同
	var s1 MyString = "hello"
	var s2 string = "world"
	s1 = s2 // ✅ 可以！MyString就是string
	fmt.Printf("字符串: %s\n", s1)

	fmt.Println("\n类型定义 vs 类型别名：")
	fmt.Println("类型定义：创建新类型，不能直接赋值")
	fmt.Println("类型别名：同一类型，可以互相赋值")

	fmt.Println()
}

// ==================== 2. 类型转换 ====================

func typeConversion() {
	fmt.Println("========== 2. 类型转换 ==========")

	// 基本类型转换
	var i int = 42
	var f float64 = float64(i) // 显式转换
	var u uint = uint(f)

	fmt.Printf("int: %d\n", i)
	fmt.Printf("float64: %v\n", f)
	fmt.Printf("uint: %v\n", u)

	// 字符串和字节切片转换
	str := "Hello"
	bytes := []byte(str)  // string → []byte
	str2 := string(bytes) // []byte → string
	fmt.Printf("\n字符串: %s\n", str)
	fmt.Printf("字节: %v\n", bytes)
	fmt.Printf("转回: %s\n", str2)

	// rune切片转换
	runes := []rune(str)  // string → []rune
	str3 := string(runes) // []rune → string
	fmt.Printf("rune: %v\n", runes)
	fmt.Printf("转回: %s\n", str3)

	fmt.Println("\n⚠️  注意：")
	fmt.Println("1. Go不支持隐式类型转换")
	fmt.Println("2. 所有转换必须显式声明")
	fmt.Println("3. 不同类型的数值可能丢失精度")

	fmt.Println()
}

// ==================== 3. 类型断言 ====================

func typeAssertion() {
	fmt.Println("========== 3. 类型断言 ==========")

	// 接口变量可以存储任何类型
	var i interface{} = "hello"

	// 类型断言：单返回值（不安全）
	// s := i.(string)
	// n := i.(int)  // ❌ panic!

	// 类型断言：双返回值（安全）
	s, ok := i.(string)
	if ok {
		fmt.Printf("字符串: %s\n", s)
	}

	n, ok := i.(int)
	if ok {
		fmt.Printf("整数: %d\n", n)
	} else {
		fmt.Println("不是整数")
	}

	// 实际例子
	var data interface{} = 42

	// 根据类型做不同处理
	if v, ok := data.(int); ok {
		fmt.Printf("\n整数值: %d, 两倍: %d\n", v, v*2)
	}

	if v, ok := data.(string); ok {
		fmt.Printf("字符串值: %s\n", v)
	}

	fmt.Println()
}

// ==================== 4. 类型开关 ====================

func describe(i interface{}) {
	// 类型开关：根据类型执行不同代码
	switch v := i.(type) {
	case int:
		fmt.Printf("整数: %d\n", v)
	case float64:
		fmt.Printf("浮点数: %.2f\n", v)
	case string:
		fmt.Printf("字符串: %s (长度=%d)\n", v, len(v))
	case bool:
		fmt.Printf("布尔值: %v\n", v)
	case nil:
		fmt.Println("nil值")
	default:
		fmt.Printf("未知类型: %T\n", v)
	}
}

func typeSwitch() {
	fmt.Println("========== 4. 类型开关 ==========")

	describe(42)
	describe(3.14)
	describe("hello")
	describe(true)
	describe(nil)
	describe([]int{1, 2, 3})

	fmt.Println("\n类型开关特点：")
	fmt.Println("1. 只能用于接口类型")
	fmt.Println("2. .(type)只能在switch中使用")
	fmt.Println("3. 每个case自动获得正确类型的变量")

	fmt.Println()
}

// ==================== 5. 自定义类型的方法 ====================

type Distance float64

// 为自定义类型添加方法
func (d Distance) Meters() float64 {
	return float64(d)
}

func (d Distance) Kilometers() float64 {
	return float64(d) / 1000
}

func (d Distance) String() string {
	return fmt.Sprintf("%.2fm", d)
}

func customTypeMethods() {
	fmt.Println("========== 5. 自定义类型的方法 ==========")

	var d Distance = 1500

	fmt.Printf("距离: %s\n", d)
	fmt.Printf("米: %.2f\n", d.Meters())
	fmt.Printf("千米: %.2f\n", d.Kilometers())

	fmt.Println("\n自定义类型的优势：")
	fmt.Println("1. 可以添加方法")
	fmt.Println("2. 类型安全")
	fmt.Println("3. 代码更清晰")

	fmt.Println()
}

// ==================== 6. 类型嵌入 ====================

type Engine struct {
	Power int
}

func (e Engine) Start() {
	fmt.Println("引擎启动")
}

type Car struct {
	Engine // 嵌入Engine类型
	Brand  string
}

func typeEmbedding() {
	fmt.Println("========== 6. 类型嵌入 ==========")

	car := Car{
		Engine: Engine{Power: 150},
		Brand:  "Toyota",
	}

	// 可以直接访问嵌入类型的字段和方法
	fmt.Printf("品牌: %s\n", car.Brand)
	fmt.Printf("功率: %d\n", car.Power) // 直接访问Engine.Power
	car.Start()                       // 直接调用Engine.Start()

	// 也可以通过类型名访问
	fmt.Printf("功率: %d\n", car.Engine.Power)

	fmt.Println()
}

// ==================== 7. 类型实战：单位转换 ====================

type Meter float64
type Foot float64

const meterToFootRatio = 3.28084

func (m Meter) ToFoot() Foot {
	return Foot(m * meterToFootRatio)
}

func (f Foot) ToMeter() Meter {
	return Meter(f / meterToFootRatio)
}

func typePractice() {
	fmt.Println("========== 7. 实战：单位转换 ==========")

	var m Meter = 10
	f := m.ToFoot()
	fmt.Printf("%.2f米 = %.2f英尺\n", m, f)

	var f2 Foot = 100
	m2 := f2.ToMeter()
	fmt.Printf("%.2f英尺 = %.2f米\n", f2, m2)

	fmt.Println("\n类型安全的好处：")
	fmt.Println("编译器防止单位混淆")
	fmt.Println("// var result = Meter(10) + Foot(5) // ❌ 编译错误")

	fmt.Println()
}

// ==================== 总结 ====================

func main() {
	typeDefinitionVsAlias() // 类型定义vs别名
	typeConversion()        // 类型转换
	typeAssertion()         // 类型断言
	typeSwitch()            // 类型开关
	customTypeMethods()     // 自定义类型方法
	typeEmbedding()         // 类型嵌入
	typePractice()          // 实战

	fmt.Println("==================== 类型系统总结 ====================")
	fmt.Println("1. 类型定义创建新类型，类型别名是同一类型")
	fmt.Println("2. Go不支持隐式类型转换")
	fmt.Println("3. 类型断言用于接口→具体类型")
	fmt.Println("4. 类型开关处理多种类型")
	fmt.Println("5. 自定义类型可以添加方法")
	fmt.Println("6. 类型嵌入实现组合")
	fmt.Println()
	fmt.Println("🎯 记住：类型安全防止错误！")
}
