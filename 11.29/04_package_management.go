package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

/*
==================== Go 包管理完全指南 ====================

包（Package）是Go代码组织的基本单位

关键概念：
1. package声明
2. import导入
3. 可见性规则（大写=public，小写=private）
4. init函数
5. 包的组织结构
*/

// ==================== 1. 包的基础概念 ====================

func packageBasics() {
	fmt.Println("========== 1. 包的基础概念 ==========")

	fmt.Println("什么是包？")
	fmt.Println("- 包是Go代码的组织单位")
	fmt.Println("- 每个Go文件都属于一个包")
	fmt.Println("- 同一目录下的文件必须属于同一个包")
	fmt.Println("- package main是程序入口")

	fmt.Println("\npackage声明：")
	fmt.Println("// package main     - 可执行程序")
	fmt.Println("// package mylib    - 库包")

	fmt.Println()
}

// ==================== 2. import导入 ====================

func importPackages() {
	fmt.Println("========== 2. import导入 ==========")

	// 使用标准库
	fmt.Println("π ≈", math.Pi)
	fmt.Println("sqrt(16) =", math.Sqrt(16))

	// 使用time包
	now := time.Now()
	fmt.Println("当前时间:", now.Format("2006-01-02 15:04:05"))

	// 使用rand包
	rand.Seed(time.Now().UnixNano())
	fmt.Println("随机数:", rand.Intn(100))

	fmt.Println("\nimport方式：")
	fmt.Println("// import \"fmt\"              - 单个导入")
	fmt.Println("// import (                  - 多个导入（推荐）")
	fmt.Println("//     \"fmt\"")
	fmt.Println("//     \"math\"")
	fmt.Println("// )")
	fmt.Println("// import f \"fmt\"           - 别名")
	fmt.Println("// import . \"fmt\"           - 点导入（不推荐）")
	fmt.Println("// import _ \"database/sql\" - 仅初始化")

	fmt.Println()
}

// ==================== 3. 可见性规则 ====================

// 公开的（Exported）：首字母大写
type PublicType struct {
	PublicField  int // 公开字段
	privateField int // 私有字段
}

// 公开的函数
func PublicFunction() {
	fmt.Println("这是公开函数，可以被其他包调用")
}

// 私有的函数
func privateFunction() {
	fmt.Println("这是私有函数，只能在本包内调用")
}

// 公开的常量
const PublicConst = 100

// 私有的常量
const privateConst = 200

func visibilityRules() {
	fmt.Println("========== 3. 可见性规则 ==========")

	fmt.Println("可见性规则（Go vs C++/Java）：")
	fmt.Println("Go: 首字母大写 = public")
	fmt.Println("    首字母小写 = private")
	fmt.Println()
	fmt.Println("C++/Java: public/private/protected关键字")

	fmt.Println("\n示例：")
	fmt.Println("✅ type Person struct     - 公开")
	fmt.Println("✅ func GetName()         - 公开")
	fmt.Println("❌ type person struct     - 私有")
	fmt.Println("❌ func getName()         - 私有")

	// 使用
	pub := PublicType{
		PublicField:  10,
		privateField: 20, // 本包内可以访问私有字段
	}
	fmt.Printf("\n值: %+v\n", pub)

	PublicFunction()
	privateFunction() // 本包内可以调用

	fmt.Println()
}

// ==================== 4. init函数 ====================

// init函数在包初始化时自动执行
func init() {
	fmt.Println("[init] 包初始化...")
}

// 可以有多个init函数
func init() {
	fmt.Println("[init] 执行第二个init函数")
}

func initFunction() {
	fmt.Println("========== 4. init函数 ==========")

	fmt.Println("\ninit函数特点：")
	fmt.Println("1. 自动执行，不能手动调用")
	fmt.Println("2. 在main之前执行")
	fmt.Println("3. 一个包可以有多个init")
	fmt.Println("4. 按文件名顺序执行")
	fmt.Println("5. 常用于初始化配置、注册驱动等")

	fmt.Println("\n执行顺序：")
	fmt.Println("导入包 → 常量/变量初始化 → init() → main()")

	fmt.Println()
}

// ==================== 5. 包的组织结构 ====================

func packageOrganization() {
	fmt.Println("========== 5. 包的组织结构 ==========")

	fmt.Println("推荐的项目结构：")
	fmt.Println(`
myproject/
├── main.go              # 入口文件（package main）
├── go.mod               # 模块文件
├── utils/               # 工具包
│   ├── string.go        # package utils
│   └── math.go          # package utils
├── models/              # 数据模型
│   ├── user.go          # package models
│   └── product.go       # package models
└── handlers/            # 处理器
    ├── user.go          # package handlers
    └── product.go       # package handlers
`)

	fmt.Println("规则：")
	fmt.Println("1. 同一目录下的文件必须是同一包")
	fmt.Println("2. 包名通常与目录名相同")
	fmt.Println("3. main包只能有一个main函数")

	fmt.Println()
}

// ==================== 6. 导入路径 ====================

func importPaths() {
	fmt.Println("========== 6. 导入路径 ==========")

	fmt.Println("标准库：")
	fmt.Println("import \"fmt\"           - fmt包")
	fmt.Println("import \"net/http\"     - http子包")

	fmt.Println("\n第三方库（go.mod）：")
	fmt.Println("import \"github.com/gin-gonic/gin\"")
	fmt.Println("import \"gorm.io/gorm\"")

	fmt.Println("\n自己的包：")
	fmt.Println("import \"myproject/utils\"    - 本项目的utils包")
	fmt.Println("import \"myproject/models\"   - 本项目的models包")

	fmt.Println("\n别名导入：")
	fmt.Println("import (")
	fmt.Println("    f \"fmt\"                  - 别名为f")
	fmt.Println("    \"database/sql\"")
	fmt.Println("    _ \"github.com/go-sql-driver/mysql\"  - 仅初始化")
	fmt.Println(")")

	fmt.Println()
}

// ==================== 7. 循环依赖问题 ====================

func circularDependency() {
	fmt.Println("========== 7. 循环依赖问题 ==========")

	fmt.Println("❌ 错误示例：")
	fmt.Println("// packageA imports packageB")
	fmt.Println("// packageB imports packageA")
	fmt.Println("// 编译错误：import cycle")

	fmt.Println("\n✅ 解决方案：")
	fmt.Println("1. 提取共同依赖到第三个包")
	fmt.Println("2. 使用接口解耦")
	fmt.Println("3. 重新设计包结构")

	fmt.Println("\n示例结构：")
	fmt.Println("packageA → common ← packageB  ✅")
	fmt.Println("packageA ↔ packageB           ❌")

	fmt.Println()
}

// ==================== 8. 包管理最佳实践 ====================

func bestPractices() {
	fmt.Println("========== 8. 包管理最佳实践 ==========")

	fmt.Println("✅ DO（推荐做法）：")
	fmt.Println("1. 包名简短、小写、单数")
	fmt.Println("2. 避免package util、common等泛泛命名")
	fmt.Println("3. 一个目录一个包")
	fmt.Println("4. 公开必要的，其他保持私有")
	fmt.Println("5. 使用go.mod管理依赖")

	fmt.Println("\n❌ DON'T（不推荐）：")
	fmt.Println("1. 不要循环依赖")
	fmt.Println("2. 不要过度拆分包")
	fmt.Println("3. 不要全部导出")
	fmt.Println("4. 不要使用.导入（除了测试）")

	fmt.Println()
}

// ==================== Go vs C++/Java 包管理对比 ====================

func goVsOthers() {
	fmt.Println("========== 9. Go vs C++/Java 包管理对比 ==========")

	fmt.Println("Go包管理                   | C++/Java")
	fmt.Println("---------------------------|-----------------------")
	fmt.Println("✅ package声明             | namespace/package")
	fmt.Println("✅ 首字母大小写控制可见性   | public/private关键字")
	fmt.Println("✅ 没有子包概念             | 有包层次结构")
	fmt.Println("✅ init自动初始化           | 静态初始化块")
	fmt.Println("✅ 一个目录一个包           | 一个文件一个类")

	fmt.Println("\nGo的优势：")
	fmt.Println("1. 更简单的可见性控制")
	fmt.Println("2. 强制统一的代码组织")
	fmt.Println("3. 快速编译（依赖管理简单）")

	fmt.Println()
}

// ==================== 总结 ====================

func main() {
	// 注意：init函数会在main之前自动执行

	packageBasics()       // 包基础
	importPackages()      // 导入包
	visibilityRules()     // 可见性规则
	initFunction()        // init函数
	packageOrganization() // 包组织结构
	importPaths()         // 导入路径
	circularDependency()  // 循环依赖
	bestPractices()       // 最佳实践
	goVsOthers()          // 对比其他语言

	fmt.Println("==================== 包管理总结 ====================")
	fmt.Println("1. 首字母大写 = 公开，小写 = 私有")
	fmt.Println("2. 同一目录同一包")
	fmt.Println("3. init函数自动执行")
	fmt.Println("4. 避免循环依赖")
	fmt.Println("5. 包名简短清晰")
	fmt.Println()
	fmt.Println("🎯 记住：合理组织包是大型项目的关键！")
}
