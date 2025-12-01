package main

import (
	"fmt"
	"math"
)

// ================================
// 第一部分：接口基础 - 定义和实现
// ================================

// Shape 接口定义 - 任何实现了Area()和Perimeter()方法的类型都是Shape
// 接口是方法的集合，只要类型实现了这些方法，就自动满足接口
// 这种设计称为"鸭子类型"：如果它走起来像鸭子，叫起来像鸭子，那它就是鸭子
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle 结构体 - 实现Shape接口
type Circle struct {
	Radius float64
}

// Circle实现Area方法 - 这是隐式实现接口，不需要显式声明
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Circle实现Perimeter方法
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Rectangle 结构体 - 也实现Shape接口
type Rectangle struct {
	Width  float64
	Height float64
}

// Rectangle实现Area方法
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Rectangle实现Perimeter方法
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// 演示接口的基本使用
func basicInterfaceDemo() {
	fmt.Println("=== 第一部分：接口基础 ===")

	// 创建不同的形状对象
	circle := Circle{Radius: 5}
	rectangle := Rectangle{Width: 4, Height: 6}

	// 它们都可以赋值给Shape接口变量
	var shape1 Shape = circle
	var shape2 Shape = rectangle

	// 通过接口调用方法 - 多态性的体现
	fmt.Printf("圆形面积: %.2f, 周长: %.2f\n", shape1.Area(), shape1.Perimeter())
	fmt.Printf("矩形面积: %.2f, 周长: %.2f\n", shape2.Area(), shape2.Perimeter())

	// 接口可以放入切片中，实现统一处理
	shapes := []Shape{circle, rectangle}
	for i, shape := range shapes {
		fmt.Printf("形状%d - 面积: %.2f\n", i+1, shape.Area())
	}
}

// ================================
// 第二部分：空接口 interface{} 的使用
// ================================

// 空接口可以接受任何类型的值，类似于其他语言中的Object类型
// 在Go 1.18+中，推荐使用any关键字代替interface{}

// 接受任何类型参数的函数
func printAnything(value any) {
	fmt.Printf("值: %v, 类型: %T\n", value, value)
}

// 返回空接口的函数
func createDynamicValue() any {
	// 可以根据条件返回不同类型的值
	return "这是一个字符串"
	// 也可以返回: return 42 或 return Circle{Radius: 3}
}

// 演示空接口的使用
func emptyInterfaceDemo() {
	fmt.Println("\n=== 第二部分：空接口 ===")

	// 空接口可以存储任何类型的值
	var anything any

	anything = "Hello, World!"
	printAnything(anything)

	anything = 42
	printAnything(anything)

	anything = Circle{Radius: 3}
	printAnything(anything)

	// 空接口在容器类数据结构中很有用
	mixedSlice := []any{"字符串", 123, true, 3.14, Circle{Radius: 2}}
	for _, item := range mixedSlice {
		printAnything(item)
	}
}

// ================================
// 第三部分：类型断言和类型开关
// ================================

// 类型断言：检查接口值的具体类型
func typeAssertionDemo() {
	fmt.Println("\n=== 第三部分：类型断言 ===")

	var shape Shape = Circle{Radius: 5}

	// 方法1：安全的类型断言（推荐）
	if circle, ok := shape.(Circle); ok {
		fmt.Printf("这是一个圆形，半径: %.1f\n", circle.Radius)
	} else {
		fmt.Println("这不是一个圆形")
	}

	// 方法2：直接类型断言（可能panic）
	shape = Rectangle{Width: 4, Height: 6}
	// rect := shape.(Rectangle) // 如果类型不匹配会panic
	// fmt.Printf("矩形宽度: %.1f\n", rect.Width)

	// 更安全的做法
	if rect, ok := shape.(Rectangle); ok {
		fmt.Printf("这是一个矩形，宽度: %.1f, 高度: %.1f\n", rect.Width, rect.Height)
	}
}

// 类型开关：处理多种可能类型
func typeSwitchDemo(value any) {
	fmt.Println("\n=== 第四部分：类型开关 ===")

	switch v := value.(type) {
	case int:
		fmt.Printf("整数: %d\n", v)
	case string:
		fmt.Printf("字符串: %s\n", v)
	case bool:
		fmt.Printf("布尔值: %t\n", v)
	case Circle:
		fmt.Printf("圆形 - 半径: %.1f, 面积: %.2f\n", v.Radius, v.Area())
	case Rectangle:
		fmt.Printf("矩形 - 宽度: %.1f, 高度: %.1f, 面积: %.2f\n",
			v.Width, v.Height, v.Area())
	default:
		fmt.Printf("未知类型: %T\n", v)
	}
}

// ================================
// 第四部分：接口组合和嵌入
// ================================

// 定义多个小接口
type Mover interface {
	Move()
}

type Speaker interface {
	Speak() string
}

// 通过组合创建更大的接口
// Animal接口组合了Mover和Speaker接口
// 这意味着任何实现Animal接口的类型必须同时实现Move()和Speak()方法
type Animal interface {
	Mover
	Speaker
}

// Dog结构体实现Animal接口
type Dog struct {
	Name string
}

func (d Dog) Move() {
	fmt.Printf("%s 在奔跑...\n", d.Name)
}

func (d Dog) Speak() string {
	return "汪汪!"
}

// 接口嵌入演示
func interfaceCompositionDemo() {
	fmt.Println("\n=== 第五部分：接口组合 ===")

	dog := Dog{Name: "旺财"}

	// Dog实现了Animal接口
	var animal Animal = dog
	animal.Move()
	fmt.Printf("%s 说: %s\n", dog.Name, animal.Speak())

	// 也可以单独使用小接口
	var mover Mover = dog
	mover.Move()

	var speaker Speaker = dog
	fmt.Printf("叫声: %s\n", speaker.Speak())
}

// ================================
// 第五部分：实践项目 - 策略模式
// ================================

// PaymentStrategy 支付策略接口
type PaymentStrategy interface {
	Pay(amount float64) string
}

// 具体的支付策略实现

// CreditCardPayment 信用卡支付
type CreditCardPayment struct {
	CardNumber string
}

func (c CreditCardPayment) Pay(amount float64) string {
	return fmt.Sprintf("使用信用卡 %s 支付 %.2f 元", c.CardNumber, amount)
}

// AlipayPayment 支付宝支付
type AlipayPayment struct {
	Account string
}

func (a AlipayPayment) Pay(amount float64) string {
	return fmt.Sprintf("使用支付宝 %s 支付 %.2f 元", a.Account, amount)
}

// WechatPayment 微信支付
type WechatPayment struct {
	OpenID string
}

func (w WechatPayment) Pay(amount float64) string {
	return fmt.Sprintf("使用微信支付 %s 支付 %.2f 元", w.OpenID, amount)
}

// PaymentProcessor 支付处理器 - 使用策略模式
type PaymentProcessor struct {
	strategy PaymentStrategy
}

func (p *PaymentProcessor) SetStrategy(strategy PaymentStrategy) {
	p.strategy = strategy
}

func (p *PaymentProcessor) ProcessPayment(amount float64) string {
	if p.strategy == nil {
		return "请先设置支付策略"
	}
	return p.strategy.Pay(amount)
}

// 策略模式演示
func strategyPatternDemo() {
	fmt.Println("\n=== 第六部分：策略模式实践 ===")

	processor := &PaymentProcessor{}

	// 使用信用卡支付
	processor.SetStrategy(CreditCardPayment{CardNumber: "1234-5678-9012-3456"})
	fmt.Println(processor.ProcessPayment(100.50))

	// 切换到支付宝支付
	processor.SetStrategy(AlipayPayment{Account: "alice@example.com"})
	fmt.Println(processor.ProcessPayment(200.75))

	// 切换到微信支付
	processor.SetStrategy(WechatPayment{OpenID: "wx123456789"})
	fmt.Println(processor.ProcessPayment(50.25))
}

// ================================
// 第六部分：实践项目 - 简单插件系统
// ================================

// Plugin 插件接口
type Plugin interface {
	Name() string
	Execute(input string) string
}

// 具体的插件实现

// UpperCasePlugin 大写转换插件
type UpperCasePlugin struct{}

func (u UpperCasePlugin) Name() string {
	return "大写转换插件"
}

func (u UpperCasePlugin) Execute(input string) string {
	return fmt.Sprintf("大写结果: %s", input)
}

// ReversePlugin 字符串反转插件
type ReversePlugin struct{}

func (r ReversePlugin) Name() string {
	return "字符串反转插件"
}

func (r ReversePlugin) Execute(input string) string {
	runes := []rune(input)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return fmt.Sprintf("反转结果: %s", string(runes))
}

// PluginManager 插件管理器
type PluginManager struct {
	plugins map[string]Plugin
}

func NewPluginManager() *PluginManager {
	return &PluginManager{
		plugins: make(map[string]Plugin),
	}
}

func (pm *PluginManager) Register(plugin Plugin) {
	pm.plugins[plugin.Name()] = plugin
	fmt.Printf("插件注册成功: %s\n", plugin.Name())
}

func (pm *PluginManager) Execute(pluginName string, input string) string {
	plugin, exists := pm.plugins[pluginName]
	if !exists {
		return fmt.Sprintf("插件不存在: %s", pluginName)
	}
	return plugin.Execute(input)
}

func (pm *PluginManager) ListPlugins() []string {
	var names []string
	for name := range pm.plugins {
		names = append(names, name)
	}
	return names
}

// 插件系统演示
func pluginSystemDemo() {
	fmt.Println("\n=== 第七部分：插件系统实践 ===")

	manager := NewPluginManager()

	// 注册插件
	manager.Register(UpperCasePlugin{})
	manager.Register(ReversePlugin{})

	// 执行插件
	input := "Hello, Go Interfaces!"

	fmt.Printf("输入字符串: %s\n", input)
	fmt.Println(manager.Execute("大写转换插件", input))
	fmt.Println(manager.Execute("字符串反转插件", input))

	// 列出所有插件
	fmt.Printf("可用插件: %v\n", manager.ListPlugins())
}

// ================================
// 主函数 - 运行所有演示
// ================================

func main() {
	fmt.Println("🚀 Go语言接口(interface)学习演示")
	fmt.Println("================================")

	// 运行所有演示
	basicInterfaceDemo()
	emptyInterfaceDemo()
	typeAssertionDemo()

	// 测试类型开关
	typeSwitchDemo(42)
	typeSwitchDemo("Hello")
	typeSwitchDemo(Circle{Radius: 3})
	typeSwitchDemo(true)

	interfaceCompositionDemo()
	strategyPatternDemo()
	pluginSystemDemo()

	fmt.Println("\n✅ 所有演示完成！")
	fmt.Println("\n📚 学习要点总结:")
	fmt.Println("1. 接口是方法的集合，实现是隐式的")
	fmt.Println("2. 空接口interface{}可以接受任何类型")
	fmt.Println("3. 类型断言和类型开关用于处理接口值的具体类型")
	fmt.Println("4. 接口组合可以实现更复杂的行为")
	fmt.Println("5. 策略模式和插件系统是接口的典型应用")
}
