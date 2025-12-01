# API 接口完全指南 - 从入门到实战

> 本文档系统讲解Web后端开发中的API接口知识，从基础概念到实战应用，适合有C++/Go基础的开发者学习。

---

## 📖 目录

1. [什么是API](#一什么是api)
2. [HTTP协议基础](#二http协议基础)
3. [RESTful API设计规范](#三restful-api设计规范)
4. [请求与响应](#四请求与响应)
5. [Go语言API实战](#五go语言api实战)
6. [常见API设计模式](#六常见api设计模式)
7. [API安全与认证](#七api安全与认证)
8. [API测试与调试](#八api测试与调试)
9. [最佳实践](#九最佳实践)

---

## 一、什么是API

### 1.1 概念理解

**API（Application Programming Interface）= 应用程序接口**

通俗理解：**API是程序之间交流的"桥梁"**

#### 生活中的类比

```
场景1：餐厅点餐
- 你（前端）：我要一份宫保鸡丁
- 服务员（API）：好的，马上为您准备
- 厨房（后端）：收到订单，开始制作
- 服务员（API）：您的菜好了
- 你（前端）：收到菜品

场景2：ATM取钱
- 你（前端）：插卡、输入密码、点击"取款500"
- ATM界面（API）：请稍等，正在处理...
- 银行系统（后端）：验证身份、检查余额、扣款
- ATM界面（API）：请取走您的钞票
- 你（前端）：拿到钱
```

**API就是这个"服务员"或"ATM界面"，负责传递请求和返回结果。**

### 1.2 Web API的本质

在Web开发中，API就是：

```
一个URL地址 + HTTP方法 + 参数 → 后端处理 → 返回JSON数据
```

**例如：**
```
前端请求：GET http://example.com/api/user/123
后端返回：{"id": 123, "name": "张三", "email": "zhangsan@example.com"}
```

### 1.3 你已经在用API了

回顾你之前写的鸿蒙+Go项目：

**后端代码（Go）：**
```go
// 这就是提供API接口！
http.HandleFunc("/api/hello", handleHello)
http.HandleFunc("/api/user", handleGetUser)
```

**前端代码（ArkTS）：**
```typescript
// 这就是调用API接口！
let response = await httpRequest.request(
    "http://192.168.1.100:8080/api/hello",
    { method: http.RequestMethod.GET }
);
```

**结论：你已经会写和调用API了，现在要做的是让它更规范、更强大。**

---

## 二、HTTP协议基础

### 2.1 HTTP是什么？

**HTTP（HyperText Transfer Protocol）= 超文本传输协议**

是客户端（前端）与服务器（后端）通信的规则。

### 2.2 HTTP请求的组成

一个完整的HTTP请求包含：

```
1. 请求行：方法 + URL + 协议版本
2. 请求头：附加信息（Content-Type、Authorization等）
3. 请求体：传递的数据（可选，GET请求通常没有）
```

**示例：**
```http
POST /api/user/login HTTP/1.1
Host: example.com
Content-Type: application/json
Authorization: Bearer your-token-here

{
  "username": "zhangsan",
  "password": "123456"
}
```

### 2.3 HTTP方法（重要！）

HTTP定义了多种方法，最常用的是这5个：

| 方法 | 含义 | 用途 | 是否有请求体 | 是否幂等 |
|------|------|------|------------|---------|
| **GET** | 获取 | 查询数据 | ❌ 无 | ✅ 是 |
| **POST** | 创建 | 新增数据 | ✅ 有 | ❌ 否 |
| **PUT** | 更新 | 修改数据（完整替换） | ✅ 有 | ✅ 是 |
| **PATCH** | 部分更新 | 修改数据（部分字段） | ✅ 有 | ❌ 否 |
| **DELETE** | 删除 | 删除数据 | ❌ 通常无 | ✅ 是 |

**幂等性说明：**
- **幂等**：多次执行同样的请求，结果相同（GET、PUT、DELETE）
- **非幂等**：多次执行会产生不同结果（POST）

**示例对比：**
```go
// GET - 查询用户信息（无论调用多少次，结果一样）
GET /api/users/123

// POST - 创建用户（每次调用都会创建新用户）
POST /api/users
{"username": "lisi"}

// PUT - 更新用户（多次调用，最终结果一样）
PUT /api/users/123
{"username": "lisi", "email": "lisi@example.com"}

// DELETE - 删除用户（第一次成功删除，后续调用返回404，但状态一致）
DELETE /api/users/123
```

### 2.4 HTTP状态码

服务器用状态码告诉客户端请求的结果：

#### 成功状态码（2xx）
```
200 OK              - 请求成功（GET、PUT）
201 Created         - 创建成功（POST）
204 No Content      - 成功但无返回内容（DELETE）
```

#### 客户端错误（4xx）
```
400 Bad Request     - 请求参数错误
401 Unauthorized    - 未登录/Token失效
403 Forbidden       - 无权限访问
404 Not Found       - 资源不存在
422 Unprocessable   - 参数验证失败
```

#### 服务器错误（5xx）
```
500 Internal Server Error  - 服务器内部错误
502 Bad Gateway           - 网关错误
503 Service Unavailable   - 服务不可用
```

**Go代码示例：**
```go
func handleGetUser(w http.ResponseWriter, r *http.Request) {
    userID := r.URL.Query().Get("id")
    
    // 参数错误 → 400
    if userID == "" {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{
            "error": "缺少id参数",
        })
        return
    }
    
    // 用户不存在 → 404
    user, err := getUserByID(userID)
    if err != nil {
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{
            "error": "用户不存在",
        })
        return
    }
    
    // 成功 → 200
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(user)
}
```

---

## 三、RESTful API设计规范

### 3.1 什么是RESTful？

**REST（Representational State Transfer）= 表现层状态转换**

通俗理解：**一套设计Web API的规范和风格**

核心思想：
1. **资源**：用URL表示（如 `/users`、`/products`）
2. **操作**：用HTTP方法表示（GET、POST、PUT、DELETE）
3. **无状态**：每次请求独立，不依赖Session

### 3.2 URL设计规范

#### ✅ 好的设计

```
资源用复数名词：
GET    /api/users              - 获取用户列表
GET    /api/users/123          - 获取ID为123的用户
POST   /api/users              - 创建新用户
PUT    /api/users/123          - 更新ID为123的用户
DELETE /api/users/123          - 删除ID为123的用户

嵌套资源：
GET    /api/users/123/orders   - 获取用户123的订单列表
GET    /api/orders/456/items   - 获取订单456的商品列表

查询参数：
GET /api/users?page=1&limit=20&sort=created_at
GET /api/products?category=electronics&price_min=100&price_max=500
```

#### ❌ 不好的设计

```
动词出现在URL中：
❌ GET  /api/getUserList
❌ POST /api/createUser
❌ POST /api/updateUser
❌ GET  /api/deleteUser?id=123

URL过于复杂：
❌ GET /api/getOrdersByUserIdAndStatus?userId=123&status=pending
✅ GET /api/users/123/orders?status=pending

混乱的命名：
❌ GET /api/user_list
❌ GET /api/UserInfo
✅ GET /api/users
```

### 3.3 RESTful完整示例：用户管理

```
用户相关API：
GET    /api/users              - 获取用户列表（分页）
GET    /api/users/123          - 获取指定用户信息
POST   /api/users              - 创建新用户
PUT    /api/users/123          - 更新用户信息（完整更新）
PATCH  /api/users/123          - 部分更新用户信息
DELETE /api/users/123          - 删除用户

用户的订单：
GET    /api/users/123/orders   - 获取用户的订单列表
GET    /api/users/123/orders/456 - 获取用户的特定订单

搜索和过滤：
GET /api/users?role=admin&status=active&page=1&limit=20
```

---

## 四、请求与响应

### 4.1 请求参数的传递方式

#### 方式1：URL路径参数

**用途：** 标识唯一资源

```go
// URL: /api/users/123
GET /api/users/:id

// Go (Gin框架)
r.GET("/api/users/:id", func(c *gin.Context) {
    userID := c.Param("id")  // "123"
    // ...
})
```

#### 方式2：查询参数（Query String）

**用途：** 过滤、排序、分页

```go
// URL: /api/users?page=1&limit=20&sort=created_at
GET /api/users?page=1&limit=20&sort=created_at

// Go
r.GET("/api/users", func(c *gin.Context) {
    page := c.Query("page")       // "1"
    limit := c.Query("limit")     // "20"
    sort := c.Query("sort")       // "created_at"
    // ...
})
```

#### 方式3：请求体（Request Body）

**用途：** 传递复杂数据（POST、PUT）

```go
// 请求
POST /api/users
Content-Type: application/json

{
  "username": "zhangsan",
  "email": "zhangsan@example.com",
  "password": "123456"
}

// Go
type CreateUserRequest struct {
    Username string `json:"username" binding:"required"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
}

r.POST("/api/users", func(c *gin.Context) {
    var req CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    // ...
})
```

#### 方式4：请求头（Headers）

**用途：** 传递认证信息、内容类型等

```go
GET /api/users
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
Content-Type: application/json

// Go
r.GET("/api/users", func(c *gin.Context) {
    token := c.GetHeader("Authorization")
    contentType := c.GetHeader("Content-Type")
    // ...
})
```

### 4.2 响应格式设计

#### 统一响应结构

**推荐格式：**
```json
{
  "code": 200,
  "message": "success",
  "data": { /* 实际数据 */ },
  "timestamp": 1701000000
}
```

**Go实现：**
```go
// 响应结构体
type Response struct {
    Code      int         `json:"code"`
    Message   string      `json:"message"`
    Data      interface{} `json:"data,omitempty"`
    Timestamp int64       `json:"timestamp"`
}

// 成功响应
func Success(c *gin.Context, data interface{}) {
    c.JSON(200, Response{
        Code:      200,
        Message:   "success",
        Data:      data,
        Timestamp: time.Now().Unix(),
    })
}

// 错误响应
func Error(c *gin.Context, code int, message string) {
    c.JSON(code, Response{
        Code:      code,
        Message:   message,
        Timestamp: time.Now().Unix(),
    })
}

// 使用
r.GET("/api/users/:id", func(c *gin.Context) {
    user, err := getUserByID(c.Param("id"))
    if err != nil {
        Error(c, 404, "用户不存在")
        return
    }
    Success(c, user)
})
```

#### 列表响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "items": [
      {"id": 1, "name": "张三"},
      {"id": 2, "name": "李四"}
    ],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

#### 错误响应格式

```json
// 单个错误
{
  "code": 400,
  "message": "参数错误",
  "error": "username字段不能为空"
}

// 多个错误（表单验证）
{
  "code": 422,
  "message": "验证失败",
  "errors": {
    "username": ["用户名不能为空", "用户名长度必须在3-20之间"],
    "email": ["邮箱格式不正确"]
  }
}
```

---

## 五、Go语言API实战

### 5.1 使用标准库（net/http）

#### 基础示例
```go
package main

import (
    "encoding/json"
    "net/http"
)

type User struct {
    ID       int    `json:"id"`
    Username string `json:"username"`
    Email    string `json:"email"`
}

func main() {
    // 注册路由
    http.HandleFunc("/api/users", handleUsers)
    http.HandleFunc("/api/users/", handleUserByID)
    
    // 启动服务
    http.ListenAndServe(":8080", nil)
}

// 处理 /api/users
func handleUsers(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        getUserList(w, r)
    case http.MethodPost:
        createUser(w, r)
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}

// 获取用户列表
func getUserList(w http.ResponseWriter, r *http.Request) {
    users := []User{
        {ID: 1, Username: "zhangsan", Email: "zhangsan@example.com"},
        {ID: 2, Username: "lisi", Email: "lisi@example.com"},
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "code":    200,
        "message": "success",
        "data":    users,
    })
}

// 创建用户
func createUser(w http.ResponseWriter, r *http.Request) {
    var user User
    if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{
            "code":    "400",
            "message": "参数错误",
        })
        return
    }
    
    // 模拟保存用户（实际应保存到数据库）
    user.ID = 3
    
    w.WriteHeader(http.StatusCreated)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "code":    201,
        "message": "创建成功",
        "data":    user,
    })
}
```

### 5.2 使用Gin框架（推荐）

#### 安装Gin
```bash
go get -u github.com/gin-gonic/gin
```

#### 完整CRUD示例
```go
package main

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
)

type User struct {
    ID       int    `json:"id"`
    Username string `json:"username" binding:"required,min=3,max=20"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password,omitempty" binding:"required,min=6"`
}

// 模拟数据库
var users = []User{
    {ID: 1, Username: "zhangsan", Email: "zhangsan@example.com"},
    {ID: 2, Username: "lisi", Email: "lisi@example.com"},
}
var nextID = 3

func main() {
    r := gin.Default()
    
    // API路由组
    api := r.Group("/api")
    {
        // 用户相关
        api.GET("/users", GetUsers)           // 获取用户列表
        api.GET("/users/:id", GetUserByID)    // 获取单个用户
        api.POST("/users", CreateUser)        // 创建用户
        api.PUT("/users/:id", UpdateUser)     // 更新用户
        api.DELETE("/users/:id", DeleteUser)  // 删除用户
    }
    
    r.Run(":8080")
}

// 获取用户列表
func GetUsers(c *gin.Context) {
    // 分页参数
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    
    c.JSON(http.StatusOK, gin.H{
        "code":    200,
        "message": "success",
        "data": gin.H{
            "items":     users,
            "total":     len(users),
            "page":      page,
            "page_size": limit,
        },
    })
}

// 获取单个用户
func GetUserByID(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    
    for _, user := range users {
        if user.ID == id {
            c.JSON(http.StatusOK, gin.H{
                "code":    200,
                "message": "success",
                "data":    user,
            })
            return
        }
    }
    
    c.JSON(http.StatusNotFound, gin.H{
        "code":    404,
        "message": "用户不存在",
    })
}

// 创建用户
func CreateUser(c *gin.Context) {
    var user User
    
    // 绑定并验证参数
    if err := c.ShouldBindJSON(&user); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "code":    400,
            "message": "参数错误",
            "error":   err.Error(),
        })
        return
    }
    
    // 检查用户名是否已存在
    for _, u := range users {
        if u.Username == user.Username {
            c.JSON(http.StatusConflict, gin.H{
                "code":    409,
                "message": "用户名已存在",
            })
            return
        }
    }
    
    // 创建用户
    user.ID = nextID
    nextID++
    user.Password = "" // 不返回密码
    users = append(users, user)
    
    c.JSON(http.StatusCreated, gin.H{
        "code":    201,
        "message": "创建成功",
        "data":    user,
    })
}

// 更新用户
func UpdateUser(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    
    var updateData User
    if err := c.ShouldBindJSON(&updateData); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "code":    400,
            "message": "参数错误",
            "error":   err.Error(),
        })
        return
    }
    
    // 查找并更新用户
    for i, user := range users {
        if user.ID == id {
            users[i].Username = updateData.Username
            users[i].Email = updateData.Email
            users[i].Password = "" // 不返回密码
            
            c.JSON(http.StatusOK, gin.H{
                "code":    200,
                "message": "更新成功",
                "data":    users[i],
            })
            return
        }
    }
    
    c.JSON(http.StatusNotFound, gin.H{
        "code":    404,
        "message": "用户不存在",
    })
}

// 删除用户
func DeleteUser(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    
    for i, user := range users {
        if user.ID == id {
            // 删除用户
            users = append(users[:i], users[i+1:]...)
            
            c.JSON(http.StatusOK, gin.H{
                "code":    200,
                "message": "删除成功",
            })
            return
        }
    }
    
    c.JSON(http.StatusNotFound, gin.H{
        "code":    404,
        "message": "用户不存在",
    })
}
```

---

## 六、常见API设计模式

### 6.1 分页

```go
// 请求
GET /api/products?page=1&page_size=20

// 响应
{
  "code": 200,
  "data": {
    "items": [...],      // 当前页数据
    "total": 156,        // 总记录数
    "page": 1,           // 当前页码
    "page_size": 20,     // 每页大小
    "total_pages": 8     // 总页数
  }
}

// Go实现
func GetProducts(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
    
    offset := (page - 1) * pageSize
    
    // 从数据库查询
    var products []Product
    var total int64
    
    db.Model(&Product{}).Count(&total)
    db.Limit(pageSize).Offset(offset).Find(&products)
    
    c.JSON(200, gin.H{
        "code": 200,
        "data": gin.H{
            "items":       products,
            "total":       total,
            "page":        page,
            "page_size":   pageSize,
            "total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
        },
    })
}
```

### 6.2 搜索与过滤

```go
// 请求
GET /api/products?keyword=手机&category=electronics&price_min=1000&price_max=5000&sort=price_asc

// Go实现
func SearchProducts(c *gin.Context) {
    keyword := c.Query("keyword")
    category := c.Query("category")
    priceMin := c.Query("price_min")
    priceMax := c.Query("price_max")
    sort := c.DefaultQuery("sort", "created_at_desc")
    
    query := db.Model(&Product{})
    
    // 关键词搜索
    if keyword != "" {
        query = query.Where("name LIKE ? OR description LIKE ?", 
            "%"+keyword+"%", "%"+keyword+"%")
    }
    
    // 分类过滤
    if category != "" {
        query = query.Where("category = ?", category)
    }
    
    // 价格范围
    if priceMin != "" {
        query = query.Where("price >= ?", priceMin)
    }
    if priceMax != "" {
        query = query.Where("price <= ?", priceMax)
    }
    
    // 排序
    switch sort {
    case "price_asc":
        query = query.Order("price ASC")
    case "price_desc":
        query = query.Order("price DESC")
    default:
        query = query.Order("created_at DESC")
    }
    
    var products []Product
    query.Find(&products)
    
    c.JSON(200, gin.H{
        "code": 200,
        "data": products,
    })
}
```

### 6.3 文件上传

```go
func UploadFile(c *gin.Context) {
    // 获取上传的文件
    file, err := c.FormFile("file")
    if err != nil {
        c.JSON(400, gin.H{"code": 400, "message": "文件上传失败"})
        return
    }
    
    // 验证文件类型和大小
    if file.Size > 10*1024*1024 { // 10MB
        c.JSON(400, gin.H{"code": 400, "message": "文件大小不能超过10MB"})
        return
    }
    
    // 生成唯一文件名
    filename := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
    filepath := "./uploads/" + filename
    
    // 保存文件
    if err := c.SaveUploadedFile(file, filepath); err != nil {
        c.JSON(500, gin.H{"code": 500, "message": "文件保存失败"})
        return
    }
    
    c.JSON(200, gin.H{
        "code": 200,
        "message": "上传成功",
        "data": gin.H{
            "filename": filename,
            "url":      "/uploads/" + filename,
        },
    })
}
```

### 6.4 批量操作

```go
// 批量删除
DELETE /api/users/batch
Body: {"ids": [1, 2, 3, 4, 5]}

func BatchDeleteUsers(c *gin.Context) {
    var req struct {
        IDs []int `json:"ids" binding:"required"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
        return
    }
    
    // 批量删除
    result := db.Delete(&User{}, req.IDs)
    
    c.JSON(200, gin.H{
        "code": 200,
        "message": "删除成功",
        "data": gin.H{
            "deleted_count": result.RowsAffected,
        },
    })
}
```

---

## 七、API安全与认证

### 7.1 JWT Token认证

**流程：**
```
1. 用户登录 → 后端验证 → 生成JWT Token → 返回给前端
2. 前端保存Token（localStorage/Cookie）
3. 后续请求在Header中携带Token
4. 后端验证Token → 允许/拒绝访问
```

**Go实现：**
```go
import "github.com/golang-jwt/jwt/v5"

var jwtSecret = []byte("your-secret-key")

// JWT Claims
type Claims struct {
    UserID   int    `json:"user_id"`
    Username string `json:"username"`
    jwt.RegisteredClaims
}

// 生成Token
func GenerateToken(userID int, username string) (string, error) {
    claims := Claims{
        UserID:   userID,
        Username: username,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
}

// 验证Token
func ParseToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return jwtSecret, nil
    })
    
    if err != nil {
        return nil, err
    }
    
    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }
    
    return nil, errors.New("invalid token")
}

// 认证中间件
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 从Header获取Token
        tokenString := c.GetHeader("Authorization")
        if tokenString == "" {
            c.JSON(401, gin.H{"code": 401, "message": "未登录"})
            c.Abort()
            return
        }
        
        // 移除"Bearer "前缀
        if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
            tokenString = tokenString[7:]
        }
        
        // 验证Token
        claims, err := ParseToken(tokenString)
        if err != nil {
            c.JSON(401, gin.H{"code": 401, "message": "Token无效"})
            c.Abort()
            return
        }
        
        // 将用户信息存入Context
        c.Set("user_id", claims.UserID)
        c.Set("username", claims.Username)
        
        c.Next()
    }
}

// 登录接口
func Login(c *gin.Context) {
    var req struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
        return
    }
    
    // 验证用户名密码（实际应查询数据库并验证加密密码）
    var user User
    db.Where("username = ?", req.Username).First(&user)
    if user.ID == 0 {
        c.JSON(401, gin.H{"code": 401, "message": "用户名或密码错误"})
        return
    }
    
    // 生成Token
    token, _ := GenerateToken(user.ID, user.Username)
    
    c.JSON(200, gin.H{
        "code":    200,
        "message": "登录成功",
        "data": gin.H{
            "token": token,
            "user":  user,
        },
    })
}

// 使用中间件保护路由
func main() {
    r := gin.Default()
    
    // 公开路由
    r.POST("/api/login", Login)
    r.POST("/api/register", Register)
    
    // 需要认证的路由
    auth := r.Group("/api")
    auth.Use(AuthMiddleware())
    {
        auth.GET("/profile", GetProfile)
        auth.PUT("/profile", UpdateProfile)
        auth.POST("/products", CreateProduct)
    }
    
    r.Run(":8080")
}
```

### 7.2 CORS跨域处理

```go
func CORSMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}

// 使用
r := gin.Default()
r.Use(CORSMiddleware())
```

---

## 八、API测试与调试

### 8.1 使用Postman测试

**步骤：**
1. 新建请求
2. 设置请求方法（GET/POST等）
3. 输入URL
4. 添加Headers（如Authorization）
5. 设置Body（POST/PUT）
6. 点击Send发送请求
7. 查看响应

**示例：测试登录API**
```
POST http://localhost:8080/api/login
Headers:
  Content-Type: application/json
Body (raw JSON):
{
  "username": "zhangsan",
  "password": "123456"
}
```

### 8.2 使用curl测试

```bash
# GET请求
curl http://localhost:8080/api/users

# POST请求
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"username":"lisi","email":"lisi@example.com","password":"123456"}'

# 带Token的请求
curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."

# PUT请求
curl -X PUT http://localhost:8080/api/users/123 \
  -H "Content-Type: application/json" \
  -d '{"username":"wangwu","email":"wangwu@example.com"}'

# DELETE请求
curl -X DELETE http://localhost:8080/api/users/123
```

### 8.3 Go单元测试

```go
import (
    "testing"
    "net/http/httptest"
    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
)

func TestGetUsers(t *testing.T) {
    // 设置Gin为测试模式
    gin.SetMode(gin.TestMode)
    
    // 创建测试路由
    r := gin.Default()
    r.GET("/api/users", GetUsers)
    
    // 创建测试请求
    req := httptest.NewRequest("GET", "/api/users?page=1&limit=10", nil)
    w := httptest.NewRecorder()
    
    // 执行请求
    r.ServeHTTP(w, req)
    
    // 断言
    assert.Equal(t, 200, w.Code)
    assert.Contains(t, w.Body.String(), "success")
}
```

---

## 九、最佳实践

### 9.1 API版本控制

```go
// 方式1：URL路径版本
r.Group("/api/v1")
r.Group("/api/v2")

// 方式2：Header版本
r.Use(func(c *gin.Context) {
    version := c.GetHeader("API-Version")
    if version == "v2" {
        // 使用v2逻辑
    }
})
```

### 9.2 统一错误处理

```go
// 自定义错误类型
type APIError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}

// 错误处理中间件
func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        
        if len(c.Errors) > 0 {
            err := c.Errors.Last()
            c.JSON(500, APIError{
                Code:    500,
                Message: err.Error(),
            })
        }
    }
}
```

### 9.3 请求日志

```go
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        c.Next()
        
        duration := time.Since(start)
        log.Printf("[%s] %s %s %d %v",
            c.Request.Method,
            c.Request.URL.Path,
            c.ClientIP(),
            c.Writer.Status(),
            duration,
        )
    }
}
```

### 9.4 限流

```go
import "golang.org/x/time/rate"

var limiter = rate.NewLimiter(10, 100) // 每秒10个请求，突发100个

func RateLimitMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        if !limiter.Allow() {
            c.JSON(429, gin.H{
                "code":    429,
                "message": "请求过于频繁",
            })
            c.Abort()
            return
        }
        c.Next()
    }
}
```

---

## 📚 总结

### 核心要点回顾

1. **API本质**：URL + HTTP方法 + 参数 → 处理 → 返回JSON
2. **HTTP方法**：GET查询、POST创建、PUT更新、DELETE删除
3. **RESTful设计**：资源用名词、操作用HTTP方法、URL层级清晰
4. **统一响应格式**：code、message、data结构
5. **认证授权**：JWT Token是主流方案
6. **错误处理**：明确的错误码和错误信息

### 学习路径建议

1. ✅ **已掌握**：基础HTTP、简单API实现
2. 📝 **接下来学**：Gin框架、数据库操作、JWT认证
3. 🚀 **进阶目标**：微服务、性能优化、监控告警

### 实战项目推荐

- **入门**：用户管理系统（CRUD + 登录）
- **进阶**：博客系统（文章、评论、标签、搜索）
- **高级**：电商系统（商品、订单、支付、库存）

---

**记住：API开发的核心不是记住所有技术细节，而是理解"请求-处理-响应"的本质，然后根据实际需求选择合适的技术方案。**

**你已经有了很好的基础，接下来多写多练，很快就能熟练掌握API开发！**
