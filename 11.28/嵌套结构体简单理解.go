package main

import "fmt"

// ==================== 嵌套结构体 - 超简单理解 ====================

/*
🎯 什么是嵌套结构体？
就是"结构体里面包含另一个结构体"，就像套娃一样！
*/

// ==================== 例子1：最简单的理解 ====================

// 地址（小盒子）
type Address struct {
	City   string
	Street string
}

// 人（大盒子，里面放了一个地址小盒子）
type Person struct {
	Name    string
	Age     int
	Address Address // ← 这就是嵌套！Person里面包含了Address
}

func example1() {
	fmt.Println("========== 例子1：命名嵌套 ==========")

	// 创建一个人
	p := Person{
		Name: "张三",
		Age:  25,
		Address: Address{ // 嵌套的地址
			City:   "深圳",
			Street: "南山区",
		},
	}

	// 访问嵌套的字段
	fmt.Printf("姓名: %s\n", p.Name)           // 直接访问
	fmt.Printf("城市: %s\n", p.Address.City)   // 通过Address访问
	fmt.Printf("街道: %s\n", p.Address.Street) // 通过Address访问

	/*
		理解：
		Person{
		    Name: "张三"
		    Age: 25
		    Address: {          ← 这是一个嵌套的结构体
		        City: "深圳"
		        Street: "南山区"
		    }
		}
	*/

	fmt.Println()
}

// ==================== 例子2：匿名嵌套（继承效果）====================

// 动物
type Animal struct {
	Name string
	Age  int
}

// 狗（继承动物）
type Dog struct {
	Animal        // ← 匿名嵌套！没有字段名
	Breed  string // 品种
}

func example2() {
	fmt.Println("========== 例子2：匿名嵌套（继承）==========")

	// 创建一个狗
	dog := Dog{
		Animal: Animal{
			Name: "旺财",
			Age:  3,
		},
		Breed: "金毛",
	}

	// 🔥 关键区别：匿名嵌套可以直接访问！
	fmt.Printf("姓名: %s\n", dog.Name) // ✅ 可以直接访问！
	fmt.Printf("年龄: %d\n", dog.Age)  // ✅ 可以直接访问！
	fmt.Printf("品种: %s\n", dog.Breed)

	// 也可以通过类型名访问
	fmt.Printf("姓名(通过Animal): %s\n", dog.Animal.Name)

	/*
		理解：匿名嵌套就像"继承"
		Dog 继承了 Animal 的所有字段
	*/

	fmt.Println()
}

// ==================== 对比：命名 vs 匿名 ====================

func comparison() {
	fmt.Println("========== 命名嵌套 vs 匿名嵌套 ==========")

	// 命名嵌套
	type Student1 struct {
		Name    string
		Address Address // 命名嵌套
	}

	s1 := Student1{
		Name:    "学生1",
		Address: Address{City: "北京", Street: "朝阳区"},
	}

	// 访问：必须通过字段名
	fmt.Printf("命名嵌套 - 城市: %s\n", s1.Address.City)
	//                                    ↑必须写Address

	// 匿名嵌套
	type Student2 struct {
		Name    string
		Address // 匿名嵌套（没有字段名）
	}

	s2 := Student2{
		Name:    "学生2",
		Address: Address{City: "上海", Street: "浦东区"},
	}

	// 访问：可以直接访问
	fmt.Printf("匿名嵌套 - 城市: %s\n", s2.City)
	//                                    ↑可以直接访问
	// 也可以通过类型名访问
	fmt.Printf("匿名嵌套 - 城市(通过Address): %s\n", s2.Address.City)

	fmt.Println()
}

// ==================== 生活中的例子 ====================

// 手机
type Phone struct {
	Brand string
	Model string
}

// 电脑
type Computer struct {
	Brand string
	CPU   string
}

// 学生（有手机和电脑）
type Student struct {
	Name     string
	Phone    Phone    // 命名嵌套：学生有一个手机
	Computer Computer // 命名嵌套：学生有一个电脑
}

func lifeExample() {
	fmt.Println("========== 生活例子：学生的设备 ==========")

	student := Student{
		Name: "李四",
		Phone: Phone{
			Brand: "Apple",
			Model: "iPhone 15",
		},
		Computer: Computer{
			Brand: "Dell",
			CPU:   "Intel i7",
		},
	}

	fmt.Printf("学生: %s\n", student.Name)
	fmt.Printf("手机: %s %s\n", student.Phone.Brand, student.Phone.Model)
	fmt.Printf("电脑: %s CPU %s\n", student.Computer.Brand, student.Computer.CPU)

	/*
		理解：
		Student 就像一个大盒子
		里面装了：
		  - 名字
		  - 手机（小盒子）
		  - 电脑（小盒子）
	*/

	fmt.Println()
}

// ==================== 多层嵌套 ====================

// 省
type Province struct {
	Name string
}

// 城市
type City struct {
	Name     string
	Province Province // 城市属于某个省
}

// 学校
type School struct {
	Name string
	City City // 学校在某个城市
}

func multiLevel() {
	fmt.Println("========== 多层嵌套 ==========")

	school := School{
		Name: "深圳大学",
		City: City{
			Name: "深圳",
			Province: Province{
				Name: "广东省",
			},
		},
	}

	// 多层访问
	fmt.Printf("学校: %s\n", school.Name)
	fmt.Printf("城市: %s\n", school.City.Name)
	fmt.Printf("省份: %s\n", school.City.Province.Name)

	/*
		理解：层层嵌套
		School {
		    Name: "深圳大学"
		    City: {
		        Name: "深圳"
		        Province: {
		            Name: "广东省"
		        }
		    }
		}
	*/

	fmt.Println()
}

// ==================== 为什么要用嵌套？====================

func whyNested() {
	fmt.Println("========== 为什么要用嵌套？==========")

	// ❌ 不用嵌套（不好）
	type PersonBad struct {
		Name    string
		Age     int
		City    string // 地址相关
		Street  string // 地址相关
		ZipCode string // 地址相关
	}

	// ✅ 用嵌套（好）
	type PersonGood struct {
		Name    string
		Age     int
		Address Address // 地址相关的都放在Address里
	}

	fmt.Println("好处:")
	fmt.Println("1. 结构清晰 - 地址相关的字段在一起")
	fmt.Println("2. 复用性强 - Address可以在多个地方使用")
	fmt.Println("3. 易于维护 - 修改地址只需改Address")

	// 例子：复用Address
	type Company struct {
		Name    string
		Address Address // 复用同一个Address结构
	}

	type School struct {
		Name    string
		Address Address // 复用同一个Address结构
	}

	fmt.Println("4. 复用 - Address被多个结构体使用")
	fmt.Println()
}

// ==================== 总结 ====================

func main() {
	example1()    // 命名嵌套
	example2()    // 匿名嵌套
	comparison()  // 对比
	lifeExample() // 生活例子
	multiLevel()  // 多层嵌套
	whyNested()   // 为什么用嵌套

	fmt.Println("==================== 总结 ====================")
	fmt.Println("1️⃣  嵌套结构体 = 结构体里面包含另一个结构体")
	fmt.Println()
	fmt.Println("2️⃣  两种嵌套方式:")
	fmt.Println("   📦 命名嵌套: Address Address  （需要通过字段名访问）")
	fmt.Println("   📦 匿名嵌套: Address          （可以直接访问，像继承）")
	fmt.Println()
	fmt.Println("3️⃣  访问方式:")
	fmt.Println("   命名: person.Address.City")
	fmt.Println("   匿名: person.City  或  person.Address.City")
	fmt.Println()
	fmt.Println("4️⃣  就像盒子套盒子:")
	fmt.Println("   Person {")
	fmt.Println("       Name: \"张三\"")
	fmt.Println("       Address {          ← 嵌套的小盒子")
	fmt.Println("           City: \"深圳\"")
	fmt.Println("       }")
	fmt.Println("   }")
	fmt.Println()
	fmt.Println("💡 记住：嵌套就是\"包含\"的意思！")
}
