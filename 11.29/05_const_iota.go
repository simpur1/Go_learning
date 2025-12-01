package main

import "fmt"

/*
==================== Go 常量和iota完全指南 ====================

常量：
- 编译时确定的值
- 使用const关键字
- 不能修改

iota：
- 常量生成器
- 用于创建枚举
- 每个const块从0开始
*/

// ==================== 1. 常量基础 ====================

const Pi = 3.14159
const (
	StatusOK       = 200
	StatusNotFound = 404
	StatusError    = 500
)

func constBasics() {
	fmt.Println("========== 1. 常量基础 ==========")

	fmt.Println("Pi =", Pi)
	fmt.Println("Status OK =", StatusOK)

	// Pi = 3.14  // ❌ 错误：常量不能修改

	fmt.Println("\n常量特点：")
	fmt.Println("1. 编译时确定")
	fmt.Println("2. 不能修改")
	fmt.Println("3. 可以是任意基本类型")
	fmt.Println("4. 没有地址（不能取&）")

	fmt.Println()
}

// ==================== 2. iota枚举基础 ====================

// iota从0开始，每行自动递增
const (
	Monday    = iota // 0
	Tuesday          // 1
	Wednesday        // 2
	Thursday         // 3
	Friday           // 4
	Saturday         // 5
	Sunday           // 6
)

func iotaBasics() {
	fmt.Println("========== 2. iota枚举基础 ==========")

	fmt.Println("Monday =", Monday)
	fmt.Println("Tuesday =", Tuesday)
	fmt.Println("Sunday =", Sunday)

	fmt.Println("\niota特点：")
	fmt.Println("1. 在const块中使用")
	fmt.Println("2. 第一个常量为0")
	fmt.Println("3. 每行自动+1")
	fmt.Println("4. 每个const块重新开始")

	fmt.Println()
}

// ==================== 3. iota跳过值 ====================

const (
	_  = iota             // 0 跳过
	KB = 1 << (10 * iota) // 1 << 10 = 1024
	MB                    // 1 << 20 = 1048576
	GB                    // 1 << 30 = 1073741824
	TB                    // 1 << 40
)

func iotaSkipValues() {
	fmt.Println("========== 3. iota跳过值 ==========")

	fmt.Println("使用_跳过第一个值：")
	fmt.Printf("KB = %d (1024)\n", KB)
	fmt.Printf("MB = %d (1048576)\n", MB)
	fmt.Printf("GB = %d (1073741824)\n", GB)

	fmt.Println("\n位移运算创建2的幂：")
	fmt.Println("1 << 10 = 1024 (KB)")
	fmt.Println("1 << 20 = 1048576 (MB)")
	fmt.Println("1 << 30 = 1073741824 (GB)")

	fmt.Println()
}

// ==================== 4. iota表达式 ====================

const (
	FlagRead    = 1 << iota // 1 << 0 = 1
	FlagWrite               // 1 << 1 = 2
	FlagExecute             // 1 << 2 = 4
)

const (
	B   = 1 << (10 * iota) // 1
	KiB                    // 1024
	MiB                    // 1048576
	GiB                    // 1073741824
)

func iotaExpressions() {
	fmt.Println("========== 4. iota表达式 ==========")

	fmt.Println("位标志（Bit Flags）：")
	fmt.Printf("Read = %b (%d)\n", FlagRead, FlagRead)
	fmt.Printf("Write = %b (%d)\n", FlagWrite, FlagWrite)
	fmt.Printf("Execute = %b (%d)\n", FlagExecute, FlagExecute)

	// 组合标志
	rwx := FlagRead | FlagWrite | FlagExecute
	fmt.Printf("RWX = %b (%d)\n", rwx, rwx)

	// 检查标志
	hasWrite := rwx&FlagWrite != 0
	fmt.Printf("有写权限: %v\n", hasWrite)

	fmt.Println("\n字节单位：")
	fmt.Printf("B = %d\n", B)
	fmt.Printf("KiB = %d\n", KiB)
	fmt.Printf("MiB = %d\n", MiB)
	fmt.Printf("GiB = %d\n", GiB)

	fmt.Println()
}

// ==================== 5. 多个iota ====================

const (
	a, b = iota, iota + 10 // 0, 10
	c, d                   // 1, 11
	e, f                   // 2, 12
)

func multipleIota() {
	fmt.Println("========== 5. 多个iota ==========")

	fmt.Printf("a=%d, b=%d\n", a, b)
	fmt.Printf("c=%d, d=%d\n", c, d)
	fmt.Printf("e=%d, f=%d\n", e, f)

	fmt.Println("\n同一行多个iota值相同")

	fmt.Println()
}

// ==================== 6. 类型化常量 ====================

type Weekday int

const (
	Sun Weekday = iota
	Mon
	Tue
	Wed
	Thu
	Fri
	Sat
)

// 为类型添加方法
func (w Weekday) String() string {
	names := []string{
		"Sunday", "Monday", "Tuesday", "Wednesday",
		"Thursday", "Friday", "Saturday",
	}
	if w < 0 || int(w) >= len(names) {
		return "Unknown"
	}
	return names[w]
}

func (w Weekday) IsWeekend() bool {
	return w == Sun || w == Sat
}

func typedConstants() {
	fmt.Println("========== 6. 类型化常量 ==========")

	day := Mon
	fmt.Printf("%v (值=%d)\n", day, day)
	fmt.Printf("是周末: %v\n", day.IsWeekend())

	weekend := Sat
	fmt.Printf("%v (值=%d)\n", weekend, weekend)
	fmt.Printf("是周末: %v\n", weekend.IsWeekend())

	fmt.Println("\n类型化常量的优势：")
	fmt.Println("1. 类型安全")
	fmt.Println("2. 可以添加方法")
	fmt.Println("3. 代码更清晰")

	fmt.Println()
}

// ==================== 7. 实战：HTTP状态码 ====================

type HTTPStatus int

const (
	// 2xx 成功
	OK       HTTPStatus = 200
	Created  HTTPStatus = 201
	Accepted HTTPStatus = 202

	// 4xx 客户端错误
	BadRequest   HTTPStatus = 400
	Unauthorized HTTPStatus = 401
	Forbidden    HTTPStatus = 403
	NotFound     HTTPStatus = 404

	// 5xx 服务器错误
	InternalServerError HTTPStatus = 500
	BadGateway          HTTPStatus = 502
)

func (s HTTPStatus) String() string {
	switch s {
	case OK:
		return "200 OK"
	case Created:
		return "201 Created"
	case BadRequest:
		return "400 Bad Request"
	case Unauthorized:
		return "401 Unauthorized"
	case NotFound:
		return "404 Not Found"
	case InternalServerError:
		return "500 Internal Server Error"
	default:
		return fmt.Sprintf("%d Unknown", s)
	}
}

func (s HTTPStatus) IsSuccess() bool {
	return s >= 200 && s < 300
}

func (s HTTPStatus) IsClientError() bool {
	return s >= 400 && s < 500
}

func (s HTTPStatus) IsServerError() bool {
	return s >= 500 && s < 600
}

func practiceHTTPStatus() {
	fmt.Println("========== 7. 实战：HTTP状态码 ==========")

	statuses := []HTTPStatus{OK, NotFound, InternalServerError}

	for _, status := range statuses {
		fmt.Printf("%s - 成功:%v, 客户端错误:%v, 服务器错误:%v\n",
			status,
			status.IsSuccess(),
			status.IsClientError(),
			status.IsServerError())
	}

	fmt.Println()
}

// ==================== 8. Go vs C++ 枚举对比 ====================

func goVsCppEnum() {
	fmt.Println("========== 8. Go vs C++ 枚举对比 ==========")

	fmt.Println("Go枚举（iota）             | C++ enum")
	fmt.Println("---------------------------|-----------------------")
	fmt.Println("✅ 使用const + iota        | enum/enum class")
	fmt.Println("✅ 自动递增                | 自动递增")
	fmt.Println("✅ 可以表达式              | 可以指定值")
	fmt.Println("✅ 可以为类型添加方法      | ❌ 不能（普通enum）")
	fmt.Println("❌ 不是独立的语言特性      | ✅ 独立特性")

	fmt.Println("\nGo的优势：")
	fmt.Println("1. 可以为枚举类型添加方法")
	fmt.Println("2. 类型安全（如果使用类型化常量）")
	fmt.Println("3. 灵活的表达式")

	fmt.Println()
}

// ==================== 总结 ====================

func main() {
	constBasics()        // 常量基础
	iotaBasics()         // iota基础
	iotaSkipValues()     // 跳过值
	iotaExpressions()    // iota表达式
	multipleIota()       // 多个iota
	typedConstants()     // 类型化常量
	practiceHTTPStatus() // 实战
	goVsCppEnum()        // 对比C++

	fmt.Println("==================== 常量和iota总结 ====================")
	fmt.Println("1. const定义常量，不可修改")
	fmt.Println("2. iota用于创建枚举")
	fmt.Println("3. iota在每个const块中从0开始")
	fmt.Println("4. 可以用位移创建位标志")
	fmt.Println("5. 类型化常量可以添加方法")
	fmt.Println("6. 使用_跳过不需要的值")
	fmt.Println()
	fmt.Println("🎯 记住：iota让枚举定义更简洁！")
}
