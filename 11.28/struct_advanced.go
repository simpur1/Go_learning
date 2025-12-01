package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// ==================== 1. 嵌套结构体 ====================

// 基础结构体
type Address struct {
	Province string `json:"province"`
	City     string `json:"city"`
	Street   string `json:"street"`
	ZipCode  string `json:"zip_code"`
}

// 嵌套其他结构体
type Person struct {
	Name    string  `json:"name"`
	Age     int     `json:"age"`
	Address Address `json:"address"` // 直接嵌套
}

// 匿名嵌套（组合/继承效果）
type Employee struct {
	Person                      // 匿名嵌套，继承Person的所有字段和方法
	EmployeeID string           `json:"employee_id"`
	Department string           `json:"department"`
	Salary     float64          `json:"salary"`
	Manager    *Employee        `json:"manager,omitempty"` // 指针类型，可能为nil
	Skills     []string         `json:"skills"`
	JoinDate   time.Time        `json:"join_date"`
	Extra      map[string]any   `json:"extra,omitempty"` // 额外信息
}

// 多层嵌套
type Company struct {
	Name      string     `json:"name"`
	CEO       Employee   `json:"ceo"`
	Employees []Employee `json:"employees"`
	Address   Address    `json:"address"`
}

// ==================== 2. 结构体方法 ====================

// 值接收者方法：接收的是副本，不会修改原始数据
func (p Person) String() string {
	return fmt.Sprintf("%s (%d岁) - %s %s", p.Name, p.Age, p.Address.City, p.Address.Street)
}

// 值接收者：尝试修改（无效）
func (p Person) TryChangeAge(newAge int) {
	p.Age = newAge // 只修改副本，不影响原始对象
	fmt.Printf("  [值接收者内部] Age已改为: %d\n", p.Age)
}

// 指针接收者方法：接收的是指针，可以修改原始数据
func (p *Person) ChangeAge(newAge int) {
	p.Age = newAge // 通过指针修改原始对象
	fmt.Printf("  [指针接收者内部] Age已改为: %d\n", p.Age)
}

// 指针接收者：复杂操作
func (p *Person) MoveTo(province, city, street string) {
	p.Address = Address{
		Province: province,
		City:     city,
		Street:   street,
	}
}

// Employee的方法（继承了Person的方法）
func (e Employee) GetInfo() string {
	return fmt.Sprintf("%s - %s部门 (工号: %s)", e.Name, e.Department, e.EmployeeID)
}

// 指针接收者：修改薪资
func (e *Employee) RaiseSalary(percent float64) {
	e.Salary = e.Salary * (1 + percent/100)
}

// 指针接收者：添加技能
func (e *Employee) AddSkill(skill string) {
	e.Skills = append(e.Skills, skill)
}

// 值接收者：计算年薪（不修改数据）
func (e Employee) AnnualSalary() float64 {
	return e.Salary * 12
}

// 值接收者：检查是否有某技能
func (e Employee) HasSkill(skill string) bool {
	for _, s := range e.Skills {
		if s == skill {
			return true
		}
	}
	return false
}

// ==================== 3. 结构体标签详解 ====================

// JSON标签示例
type User struct {
	ID        int       `json:"id"`                         // 正常映射
	Username  string    `json:"username"`                   // 正常映射
	Password  string    `json:"-"`                          // 忽略此字段（不会被序列化）
	Email     string    `json:"email,omitempty"`            // 如果为空值则忽略
	IsActive  bool      `json:"is_active"`                  // 下划线命名
	CreatedAt time.Time `json:"created_at"`                 // 时间类型
	UpdatedAt time.Time `json:"updated_at,omitempty"`       // 可能为空
	Profile   *Profile  `json:"profile,omitempty"`          // 指针类型，可能为nil
	Roles     []string  `json:"roles,omitempty"`            // 数组，可能为空
}

type Profile struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar,omitempty"`
	Bio      string `json:"bio,omitempty"`
}

// GORM标签示例（数据库映射）
type Product struct {
	ID          uint      `gorm:"primaryKey"`                                    // 主键
	Name        string    `gorm:"type:varchar(100);not null;unique"`             // 字符串类型，非空，唯一
	Description string    `gorm:"type:text"`                                     // 文本类型
	Price       float64   `gorm:"type:decimal(10,2);not null;default:0"`         // 小数类型
	Stock       int       `gorm:"not null;default:0"`                            // 整数，默认值
	CategoryID  uint      `gorm:"index"`                                         // 外键，创建索引
	IsActive    bool      `gorm:"default:true"`                                  // 布尔，默认true
	CreatedAt   time.Time `gorm:"autoCreateTime"`                                // 自动创建时间
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`                                // 自动更新时间
	DeletedAt   *time.Time `gorm:"index"`                                        // 软删除
}

// 多标签组合
type Article struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"type:varchar(200);not null" validate:"required,min=5,max=200"`
	Content   string    `json:"content" gorm:"type:text" validate:"required,min=10"`
	Author    string    `json:"author" gorm:"type:varchar(50);not null" validate:"required"`
	ViewCount int       `json:"view_count" gorm:"default:0"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// ==================== 4. 实战演示 ====================

func demonstrateNestedStruct() {
	fmt.Println("==================== 1. 嵌套结构体演示 ====================")
	
	// 创建嵌套结构体
	person := Person{
		Name: "张三",
		Age:  30,
		Address: Address{
			Province: "广东省",
			City:     "深圳市",
			Street:   "科技园路1号",
			ZipCode:  "518000",
		},
	}
	
	fmt.Printf("基础Person: %+v\n", person)
	fmt.Printf("String方法: %s\n\n", person.String())
	
	// 创建Employee（匿名嵌套）
	emp := Employee{
		Person: Person{
			Name: "李四",
			Age:  28,
			Address: Address{
				Province: "北京市",
				City:     "北京市",
				Street:   "中关村大街1号",
			},
		},
		EmployeeID: "EMP001",
		Department: "技术部",
		Salary:     15000.00,
		Skills:     []string{"Go", "Python", "Docker"},
		JoinDate:   time.Now().AddDate(-2, 0, 0), // 2年前入职
		Extra: map[string]any{
			"github": "https://github.com/lisi",
			"level":  "P7",
		},
	}
	
	// 匿名嵌套的好处：可以直接访问Person的字段
	fmt.Printf("Employee姓名: %s (直接访问Person的字段)\n", emp.Name)
	fmt.Printf("Employee信息: %s\n", emp.GetInfo())
	fmt.Printf("年薪: %.2f\n\n", emp.AnnualSalary())
	
	// 创建有层级关系的Employee
	manager := &Employee{
		Person: Person{
			Name: "王经理",
			Age:  35,
		},
		EmployeeID: "MGR001",
		Department: "技术部",
		Salary:     25000.00,
	}
	
	emp.Manager = manager
	fmt.Printf("Employee的经理: %s\n\n", emp.Manager.Name)
	
	// 多层嵌套
	company := Company{
		Name: "科技有限公司",
		CEO:  *manager,
		Employees: []Employee{emp},
		Address: Address{
			Province: "广东省",
			City:     "深圳市",
			Street:   "高新区1号",
		},
	}
	
	fmt.Printf("公司名称: %s\n", company.Name)
	fmt.Printf("员工数: %d\n\n", len(company.Employees))
}

func demonstrateMethodReceivers() {
	fmt.Println("==================== 2. 值接收者 vs 指针接收者 ====================")
	
	person := Person{
		Name: "赵六",
		Age:  25,
		Address: Address{
			City: "上海市",
		},
	}
	
	fmt.Printf("初始Age: %d\n", person.Age)
	
	// 值接收者：不会修改原始对象
	fmt.Println("\n调用值接收者方法 TryChangeAge(30):")
	person.TryChangeAge(30)
	fmt.Printf("调用后Age: %d (未改变！)\n", person.Age)
	
	// 指针接收者：会修改原始对象
	fmt.Println("\n调用指针接收者方法 ChangeAge(30):")
	person.ChangeAge(30)
	fmt.Printf("调用后Age: %d (已改变！)\n\n", person.Age)
	
	// Employee的方法演示
	emp := Employee{
		Person: Person{Name: "员工A", Age: 28},
		EmployeeID: "E001",
		Department: "研发部",
		Salary: 10000,
		Skills: []string{"Go"},
	}
	
	fmt.Printf("初始薪资: %.2f\n", emp.Salary)
	emp.RaiseSalary(10) // 涨薪10%
	fmt.Printf("涨薪10%%后: %.2f\n", emp.Salary)
	
	fmt.Printf("\n初始技能: %v\n", emp.Skills)
	emp.AddSkill("Kubernetes")
	emp.AddSkill("MySQL")
	fmt.Printf("学习新技能后: %v\n", emp.Skills)
	fmt.Printf("是否会Go: %v\n", emp.HasSkill("Go"))
	fmt.Printf("是否会Java: %v\n\n", emp.HasSkill("Java"))
}

func demonstrateStructTags() {
	fmt.Println("==================== 3. 结构体标签演示 ====================")
	
	// JSON标签演示
	user := User{
		ID:       1,
		Username: "zhangsan",
		Password: "secret123", // 这个字段不会被序列化
		Email:    "zhangsan@example.com",
		IsActive: true,
		CreatedAt: time.Now(),
		Profile: &Profile{
			Nickname: "小张",
			Avatar:   "avatar.jpg",
		},
		Roles: []string{"admin", "user"},
	}
	
	// 序列化为JSON
	jsonData, _ := json.MarshalIndent(user, "", "  ")
	fmt.Println("JSON序列化（注意Password字段被忽略）:")
	fmt.Println(string(jsonData))
	
	// 反序列化
	jsonStr := `{
		"id": 2,
		"username": "lisi",
		"email": "",
		"is_active": false
	}`
	
	var user2 User
	json.Unmarshal([]byte(jsonStr), &user2)
	fmt.Printf("\nJSON反序列化: %+v\n", user2)
	fmt.Printf("注意: email为空时被omitempty忽略了\n\n")
}

func demonstrateBestPractices() {
	fmt.Println("==================== 4. 最佳实践 ====================")
	
	// 1. 何时使用指针接收者
	fmt.Println("使用指针接收者的场景:")
	fmt.Println("  ✓ 需要修改接收者的值")
	fmt.Println("  ✓ 接收者是大型结构体（避免复制）")
	fmt.Println("  ✓ 保持一致性（如果某个方法用了指针接收者，其他方法也应该用）")
	
	fmt.Println("\n使用值接收者的场景:")
	fmt.Println("  ✓ 不需要修改接收者的值")
	fmt.Println("  ✓ 接收者是小型结构体或基本类型")
	fmt.Println("  ✓ 接收者是map、slice等引用类型")
	
	// 2. 结构体标签最佳实践
	fmt.Println("\n结构体标签最佳实践:")
	fmt.Println("  ✓ 使用json标签指定JSON字段名")
	fmt.Println("  ✓ 使用omitempty忽略空值")
	fmt.Println("  ✓ 使用\"-\"忽略敏感字段")
	fmt.Println("  ✓ GORM标签定义数据库约束")
	fmt.Println("  ✓ 多标签可以组合使用")
	
	// 3. 嵌套结构体最佳实践
	fmt.Println("\n嵌套结构体最佳实践:")
	fmt.Println("  ✓ 使用匿名嵌套实现组合")
	fmt.Println("  ✓ 指针类型表示可选字段")
	fmt.Println("  ✓ 合理拆分大型结构体")
	fmt.Println("  ✓ 避免循环嵌套")
}

// ==================== 对比总结 ====================

/*
值接收者 vs 指针接收者对比:

┌─────────────────┬──────────────────┬──────────────────┐
│      特性       │    值接收者      │    指针接收者    │
├─────────────────┼──────────────────┼──────────────────┤
│ 能否修改原对象  │       ✗          │       ✓          │
│ 性能（大结构体）│       差          │       好          │
│ 线程安全        │       安全        │    需要注意      │
│ nil值调用       │       不可以      │       可以        │
│ 使用场景        │ 查询、计算       │ 修改、大对象     │
└─────────────────┴──────────────────┴──────────────────┘

常用结构体标签:

JSON标签:
  json:"field_name"        - 指定JSON字段名
  json:"-"                 - 忽略此字段
  json:"field,omitempty"   - 空值时忽略

GORM标签:
  gorm:"primaryKey"        - 主键
  gorm:"unique"            - 唯一约束
  gorm:"not null"          - 非空
  gorm:"default:value"     - 默认值
  gorm:"type:varchar(100)" - 指定类型
  gorm:"index"             - 创建索引
  gorm:"foreignKey:UserID" - 外键

嵌套方式对比:

1. 命名嵌套:
   type Employee struct {
       Address Address  // 需要用 emp.Address.City
   }

2. 匿名嵌套:
   type Employee struct {
       Address          // 可以直接用 emp.City
   }

建议:
  - 小型结构体(<100字节) -> 值接收者
  - 大型结构体(>100字节) -> 指针接收者
  - 需要修改数据 -> 指针接收者
  - 只读操作 -> 值接收者
  - 保持一致性（同一结构体的方法最好都用同一种接收者）
*/

// ==================== 主函数 ====================

func main() {
	demonstrateNestedStruct()
	demonstrateMethodReceivers()
	demonstrateStructTags()
	demonstrateBestPractices()
	
	fmt.Println("\n==================== 学习要点 ====================")
	fmt.Println("1. 嵌套结构体:")
	fmt.Println("   - 命名嵌套 vs 匿名嵌套")
	fmt.Println("   - 匿名嵌套实现类似继承的效果")
	fmt.Println("   - 指针类型字段表示可选")
	
	fmt.Println("\n2. 结构体方法:")
	fmt.Println("   - 值接收者：传递副本，不修改原对象")
	fmt.Println("   - 指针接收者：传递指针，可修改原对象")
	fmt.Println("   - 选择原则：是否修改、性能考虑")
	
	fmt.Println("\n3. 结构体标签:")
	fmt.Println("   - json标签：JSON序列化/反序列化")
	fmt.Println("   - gorm标签：数据库映射")
	fmt.Println("   - omitempty：空值时忽略")
	fmt.Println("   - \"-\"：完全忽略此字段")
	
	fmt.Println("\n💡 下一步：运行代码，观察输出，理解每个概念")
}
