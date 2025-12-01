//方法 = 属于某个类型的函数

package main

import (
	"fmt"
	"math"
)

/*
==================== Go 方法和接收者完全指南 ====================

方法是什么？
- 方法是带有特殊接收者参数的函数
- 接收者出现在func关键字和方法名之间
- 类似于C++的成员函数，但更灵活

Go方法 vs C++成员函数：
1. Go可以为任何类型定义方法（不仅是struct）
2. Go没有this指针，接收者是显式的
3. Go的方法可以定义在其他文件（只要同一包）
4. Go通过接收者类型决定值传递还是指针传递
*/

// ==================== 1. 方法基础 ====================

type Rectangle struct {
	Width  float64
	Height float64
}

// 值接收者方法：接收者是类型的副本
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// 值接收者方法：周长
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func methodBasics() {
	fmt.Println("========== 1. 方法基础 ==========")

	rect := Rectangle{Width: 10, Height: 5}

	// 调用方法
	area := rect.Area()
	perimeter := rect.Perimeter()

	fmt.Printf("矩形: 宽=%v, 高=%v\n", rect.Width, rect.Height)
	fmt.Printf("面积: %v\n", area)
	fmt.Printf("周长: %v\n", perimeter)

	/*
		Go方法 vs 函数：
		方法：rect.Area()         - 更面向对象
		函数：Area(rect)          - 更函数式

		Go vs C++：
		C++: rect.area()          - this是隐式的
		Go:  rect.Area()          - 接收者是显式的
	*/

	fmt.Println()
}

// ==================== 2. 值接收者 vs 指针接收者 ====================

type Counter struct {
	Count int
}

// 值接收者：不会修改原对象
func (c Counter) IncrementValue() {
	c.Count++ // 只修改副本
	fmt.Printf("  [值接收者内] Count = %d\n", c.Count)
}

// 指针接收者：会修改原对象
func (c *Counter) IncrementPointer() {
	c.Count++ // 修改原对象
	fmt.Printf("  [指针接收者内] Count = %d\n", c.Count)
}

// 值接收者：获取值（只读）
func (c Counter) GetCount() int {
	return c.Count
}

func valueVsPointerReceiver() {
	fmt.Println("========== 2. 值接收者 vs 指针接收者 ==========")

	counter := Counter{Count: 0}

	fmt.Println("初始值:", counter.Count)

	// 值接收者调用
	fmt.Println("\n调用值接收者方法:")
	counter.IncrementValue()
	fmt.Printf("调用后: Count = %d (未改变)\n", counter.Count)

	// 指针接收者调用
	fmt.Println("\n调用指针接收者方法:")
	counter.IncrementPointer()
	fmt.Printf("调用后: Count = %d (已改变)\n", counter.Count)

	// 值也可以调用指针接收者方法（Go自动取地址）
	fmt.Println("\n值调用指针方法（Go自动&）:")
	counter.IncrementPointer() // Go自动转为 (&counter).IncrementPointer()
	fmt.Printf("Count = %d\n", counter.Count)

	// 指针也可以调用值接收者方法（Go自动解引用）
	fmt.Println("\n指针调用值方法（Go自动*）:")
	ptr := &counter
	value := ptr.GetCount() // Go自动转为 (*ptr).GetCount()
	fmt.Printf("Count = %d\n", value)

	fmt.Println()
}

// ==================== 3. 何时使用哪种接收者 ====================

type Point struct {
	X, Y float64
}

// ✅ 值接收者：不修改状态，小对象
func (p Point) Distance() float64 {
	return math.Sqrt(p.X*p.X + p.Y*p.Y)
}

// ✅ 指针接收者：需要修改状态
func (p *Point) Scale(factor float64) {
	p.X *= factor
	p.Y *= factor
}

// ✅ 指针接收者：避免拷贝大对象
type LargeData struct {
	Data [10000]int
}

func (l *LargeData) Process() {
	// 避免拷贝80KB数据
}

func whenToUseWhichReceiver() {
	fmt.Println("========== 3. 何时使用哪种接收者 ==========")

	fmt.Println("✅ 使用值接收者的情况：")
	fmt.Println("1. 方法不需要修改接收者")
	fmt.Println("2. 接收者是小对象（<= 64字节）")
	fmt.Println("3. 接收者是基本类型、slice、map")
	fmt.Println("4. 接收者是不可变对象")

	fmt.Println("\n✅ 使用指针接收者的情况：")
	fmt.Println("1. 方法需要修改接收者")
	fmt.Println("2. 接收者是大对象")
	fmt.Println("3. 保持一致性（同一类型的方法）")
	fmt.Println("4. 接收者包含sync.Mutex等不可复制的字段")

	fmt.Println("\n⚠️  最佳实践：")
	fmt.Println("如果任何方法需要指针接收者，")
	fmt.Println("那么所有方法都应该使用指针接收者（保持一致）")

	// 示例
	p := Point{X: 3, Y: 4}
	fmt.Printf("\n原始点: (%v, %v)\n", p.X, p.Y)
	fmt.Printf("距离: %v\n", p.Distance())

	p.Scale(2)
	fmt.Printf("缩放后: (%v, %v)\n", p.X, p.Y)

	fmt.Println()
}

// ==================== 4. 方法链式调用 ====================

type StringBuilder struct {
	data string
}

// 指针接收者返回指针，实现链式调用
func (sb *StringBuilder) Append(s string) *StringBuilder {
	sb.data += s
	return sb // 返回自身指针
}

func (sb *StringBuilder) Clear() *StringBuilder {
	sb.data = ""
	return sb
}

func (sb *StringBuilder) String() string {
	return sb.data
}

func methodChaining() {
	fmt.Println("========== 4. 方法链式调用 ==========")

	// 链式调用
	sb := &StringBuilder{}
	result := sb.
		Append("Hello").
		Append(" ").
		Append("World").
		String()

	fmt.Printf("链式调用结果: %s\n", result)

	/*
		链式调用要点：
		1. 方法返回接收者指针
		2. 允许连续调用多个方法
		3. 常见于Builder模式
	*/

	fmt.Println()
}

// ==================== 5. 为非结构体类型定义方法 ====================

// 自定义类型
type MyInt int

// 为int类型定义方法
func (m MyInt) Double() MyInt {
	return m * 2
}

func (m MyInt) IsEven() bool {
	return m%2 == 0
}

// 为切片定义方法
type IntSlice []int

func (s IntSlice) Sum() int {
	sum := 0
	for _, v := range s {
		sum += v
	}
	return sum
}

func (s IntSlice) Average() float64 {
	if len(s) == 0 {
		return 0
	}
	return float64(s.Sum()) / float64(len(s))
}

func methodsForCustomTypes() {
	fmt.Println("========== 5. 为非结构体类型定义方法 ==========")

	// 为int定义方法
	var num MyInt = 5
	fmt.Printf("%d 的两倍: %d\n", num, num.Double())
	fmt.Printf("%d 是偶数: %v\n", num, num.IsEven())

	// 为slice定义方法
	nums := IntSlice{1, 2, 3, 4, 5}
	fmt.Printf("\n切片: %v\n", nums)
	fmt.Printf("总和: %d\n", nums.Sum())
	fmt.Printf("平均值: %.2f\n", nums.Average())

	/*
		Go vs C++：
		C++: 只能为class/struct定义成员函数
		Go:  可以为任何自定义类型定义方法
		     （除了接口和指针类型）
	*/

	fmt.Println()
}

// ==================== 6. 方法集（Method Set）====================

type Animal struct {
	Name string
}

// 值接收者方法
func (a Animal) Speak() {
	fmt.Printf("%s makes a sound\n", a.Name)
}

// 指针接收者方法
func (a *Animal) SetName(name string) {
	a.Name = name
}

func methodSet() {
	fmt.Println("========== 6. 方法集 ==========")

	// 值类型的方法集
	animal := Animal{Name: "Dog"}
	animal.Speak()        // ✅ 值可以调用值接收者方法
	animal.SetName("Cat") // ✅ 值可以调用指针接收者方法（Go自动&）
	fmt.Printf("改名后: %s\n", animal.Name)

	// 指针类型的方法集
	animalPtr := &Animal{Name: "Bird"}
	animalPtr.Speak()          // ✅ 指针可以调用值接收者方法（Go自动*）
	animalPtr.SetName("Eagle") // ✅ 指针可以调用指针接收者方法
	fmt.Printf("改名后: %s\n", animalPtr.Name)

	fmt.Println("\n方法集规则：")
	fmt.Println("1. T类型的方法集 = 所有值接收者方法")
	fmt.Println("2. *T类型的方法集 = 所有值接收者方法 + 所有指针接收者方法")
	fmt.Println("3. Go会自动在值和指针间转换（语法糖）")

	fmt.Println()
}

// ==================== 7. 方法与接口 ====================

// 定义接口
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	Radius float64
}

// Circle实现Shape接口（值接收者）
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Square实现Shape接口（指针接收者）
type Square struct {
	Side float64
}

func (s *Square) Area() float64 {
	return s.Side * s.Side
}

func (s *Square) Perimeter() float64 {
	return 4 * s.Side
}

func methodsAndInterfaces() {
	fmt.Println("========== 7. 方法与接口 ==========")

	// Circle用值接收者实现接口
	circle := Circle{Radius: 5}
	var shape1 Shape = circle // ✅ 值可以赋给接口
	fmt.Printf("圆形面积: %.2f\n", shape1.Area())

	// Square用指针接收者实现接口
	square := Square{Side: 4}
	var shape2 Shape = &square // ✅ 必须用指针（因为方法是指针接收者）
	fmt.Printf("正方形面积: %.2f\n", shape2.Area())

	// var shape3 Shape = square // ❌ 错误！值不满足接口

	fmt.Println("\n接口实现规则：")
	fmt.Println("1. 值接收者 → 值和指针都实现接口")
	fmt.Println("2. 指针接收者 → 只有指针实现接口")
	fmt.Println("3. 建议：同一类型统一使用指针接收者")

	fmt.Println()
}

// ==================== 8. 方法实战：实现String()接口 ====================

// Person实现fmt.Stringer接口
type Person struct {
	Name string
	Age  int
}

// 实现String()方法
func (p Person) String() string {
	return fmt.Sprintf("%s (%d岁)", p.Name, p.Age)
}

func methodPractice() {
	fmt.Println("========== 8. 实战：String()接口 ==========")

	person := Person{Name: "张三", Age: 25}

	// 直接打印会调用String()方法
	fmt.Println(person) // 自动调用String()

	/*
		fmt.Stringer接口：
		type Stringer interface {
		    String() string
		}

		实现String()后，fmt.Println会自动调用
		类似于C++的operator<<重载
	*/

	fmt.Println()
}

// ==================== 9. Go vs C++ 方法对比 ====================

func goVsCppMethods() {
	fmt.Println("========== 9. Go vs C++ 方法对比 ==========")

	fmt.Println("Go方法特点                    | C++成员函数特点")
	fmt.Println("------------------------------|-----------------------------")
	fmt.Println("✅ 显式接收者参数              | ❌ 隐式this指针")
	fmt.Println("✅ 可为任何类型定义方法        | ❌ 只能为类定义")
	fmt.Println("✅ 值/指针接收者明确           | const/非const方法")
	fmt.Println("❌ 没有重载                    | ✅ 支持重载")
	fmt.Println("❌ 没有构造/析构函数           | ✅ 有构造/析构")
	fmt.Println("✅ 自动值指针转换              | ❌ 需要明确. 或 ->")

	fmt.Println("\n相似点：")
	fmt.Println("1. 都可以访问对象的字段")
	fmt.Println("2. 都有const/只读的概念（值接收者 vs const方法）")
	fmt.Println("3. 都支持方法链式调用")

	fmt.Println()
}

// ==================== 总结 ====================

func main() {
	methodBasics()           // 方法基础
	valueVsPointerReceiver() // 值vs指针接收者
	whenToUseWhichReceiver() // 何时使用哪种
	methodChaining()         // 链式调用
	methodsForCustomTypes()  // 自定义类型方法
	methodSet()              // 方法集
	methodsAndInterfaces()   // 方法与接口
	methodPractice()         // 实战
	goVsCppMethods()         // Go vs C++

	fmt.Println("==================== 方法总结 ====================")
	fmt.Println("1. 值接收者：不修改、小对象")
	fmt.Println("2. 指针接收者：需修改、大对象")
	fmt.Println("3. 保持一致性：同一类型统一接收者类型")
	fmt.Println("4. Go自动在值和指针间转换")
	fmt.Println("5. 接口实现：指针接收者只有指针满足接口")
	fmt.Println("6. 可为任何自定义类型定义方法")
	fmt.Println("7. 实现String()让对象可打印")
	fmt.Println()
	fmt.Println("🎯 记住：接收者类型决定能否修改对象！")
}
