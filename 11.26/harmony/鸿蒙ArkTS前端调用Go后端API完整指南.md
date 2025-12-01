# 鸿蒙 ArkTS 前端调用 Go 后端 API 完整指南

本文档记录从零搭建"鸿蒙 ArkTS 前端 + Go 后端 API"的完整流程，包括代码示例、联调步骤和常见问题。

---

## 一、技术架构

```
┌─────────────────┐         HTTP 请求         ┌──────────────────┐
│  鸿蒙 App       │  ──────────────────────>  │   Go 后端 API    │
│  (ArkTS 前端)   │                           │   (HTTP 服务器)   │
│                 │  <──────────────────────  │                  │
│  - UI 渲染      │         JSON 响应         │  - 业务逻辑      │
│  - 用户交互     │                           │  - 数据处理      │
│  - HTTP 调用    │                           │  - 高并发        │
└─────────────────┘                           └──────────────────┘
```

- **前端（ArkTS）**：运行在用户手机上，负责 UI 和交互。
- **后端（Go）**：运行在服务器上，提供 RESTful API，处理业务逻辑。
- **通信方式**：HTTP/HTTPS + JSON

---

## 二、Go 后端 API 实现

### 2.1 完整示例代码（`main.go`）

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "time"
)

// User 结构体 - 用于演示返回 JSON 数据
type User struct {
    ID       int    `json:"id"`
    Username string `json:"username"`
    Email    string `json:"email"`
}

// Response 统一响应结构
type Response struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

// enableCORS 中间件 - 解决跨域问题
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // 允许所有来源（生产环境应该限制具体域名）
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

        // 处理预检请求
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        next(w, r)
    }
}

// handleHello - 简单的 Hello 接口
func handleHello(w http.ResponseWriter, r *http.Request) {
    resp := Response{
        Code:    200,
        Message: "success",
        Data: map[string]string{
            "greeting": "Hello from Go backend!",
            "time":     time.Now().Format("2006-01-02 15:04:05"),
        },
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

// handleGetUser - 获取用户信息
func handleGetUser(w http.ResponseWriter, r *http.Request) {
    // 只允许 GET 请求
    if r.Method != http.MethodGet {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    // 模拟从数据库查询用户数据
    user := User{
        ID:       1,
        Username: "zhangsan",
        Email:    "zhangsan@example.com",
    }

    resp := Response{
        Code:    200,
        Message: "success",
        Data:    user,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

// handleCreateUser - 创建用户（演示 POST 请求）
func handleCreateUser(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var user User
    err := json.NewDecoder(r.Body).Decode(&user)
    if err != nil {
        resp := Response{
            Code:    400,
            Message: "Invalid request body",
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(resp)
        return
    }

    // 模拟保存到数据库（这里只是打印）
    log.Printf("Creating user: %+v\n", user)

    resp := Response{
        Code:    200,
        Message: "User created successfully",
        Data:    user,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

func main() {
    // 注册路由 + CORS 中间件
    http.HandleFunc("/api/hello", enableCORS(handleHello))
    http.HandleFunc("/api/user", enableCORS(handleGetUser))
    http.HandleFunc("/api/user/create", enableCORS(handleCreateUser))

    // 启动服务器
    port := ":8080"
    fmt.Printf("Go backend API server is running on http://localhost%s\n", port)
    log.Fatal(http.ListenAndServe(port, nil))
}
```

### 2.2 运行后端服务

```bash
# 在 e:\Go\harmony 目录下执行
go run main.go
```

输出：
```
Go backend API server is running on http://localhost:8080
```

### 2.3 测试 API（用浏览器或 Postman）

- GET 请求：`http://localhost:8080/api/hello`
- GET 请求：`http://localhost:8080/api/user`
- POST 请求：`http://localhost:8080/api/user/create`  
  请求体：
  ```json
  {
    "id": 2,
    "username": "lisi",
    "email": "lisi@example.com"
  }
  ```

---

## 三、ArkTS 前端调用示例

### 3.1 ArkTS 代码（鸿蒙侧）

在你的鸿蒙项目中（`entry/src/main/ets/pages/Index.ets`）：

```typescript
import http from '@ohos.net.http';

@Entry
@Component
struct Index {
  @State message: string = '点击按钮调用 Go API';
  @State userData: string = '';

  // 调用 Go 后端的 Hello 接口
  async callHelloAPI() {
    try {
      let httpRequest = http.createHttp();
      let response = await httpRequest.request(
        // 注意：如果用真机测试，localhost 要改成电脑的局域网 IP
        "http://192.168.1.100:8080/api/hello",
        {
          method: http.RequestMethod.GET,
          header: {
            'Content-Type': 'application/json'
          }
        }
      );

      if (response.responseCode === 200) {
        let result = JSON.parse(response.result as string);
        this.message = result.data.greeting;
        console.info('API Response:', JSON.stringify(result));
      } else {
        this.message = '请求失败: ' + response.responseCode;
      }

      httpRequest.destroy();
    } catch (error) {
      this.message = '请求出错: ' + error.message;
      console.error('Error:', error);
    }
  }

  // 调用 Go 后端的获取用户接口
  async callGetUserAPI() {
    try {
      let httpRequest = http.createHttp();
      let response = await httpRequest.request(
        "http://192.168.1.100:8080/api/user",
        {
          method: http.RequestMethod.GET,
          header: {
            'Content-Type': 'application/json'
          }
        }
      );

      if (response.responseCode === 200) {
        let result = JSON.parse(response.result as string);
        this.userData = JSON.stringify(result.data, null, 2);
      }

      httpRequest.destroy();
    } catch (error) {
      console.error('Error:', error);
    }
  }

  // 调用 Go 后端的创建用户接口（POST）
  async callCreateUserAPI() {
    try {
      let httpRequest = http.createHttp();
      let newUser = {
        id: 3,
        username: "wangwu",
        email: "wangwu@example.com"
      };

      let response = await httpRequest.request(
        "http://192.168.1.100:8080/api/user/create",
        {
          method: http.RequestMethod.POST,
          header: {
            'Content-Type': 'application/json'
          },
          extraData: JSON.stringify(newUser)
        }
      );

      if (response.responseCode === 200) {
        let result = JSON.parse(response.result as string);
        this.message = result.message;
      }

      httpRequest.destroy();
    } catch (error) {
      console.error('Error:', error);
    }
  }

  build() {
    Column() {
      Text(this.message)
        .fontSize(20)
        .margin({ bottom: 20 })

      Button('调用 Hello API')
        .onClick(() => {
          this.callHelloAPI();
        })
        .margin({ bottom: 10 })

      Button('获取用户信息')
        .onClick(() => {
          this.callGetUserAPI();
        })
        .margin({ bottom: 10 })

      Button('创建用户')
        .onClick(() => {
          this.callCreateUserAPI();
        })
        .margin({ bottom: 10 })

      Text(this.userData)
        .fontSize(14)
        .margin({ top: 20 })
    }
    .width('100%')
    .height('100%')
    .justifyContent(FlexAlign.Center)
  }
}
```

### 3.2 配置网络权限

在 `entry/src/main/module.json5` 中添加网络权限：

```json
{
  "module": {
    "requestPermissions": [
      {
        "name": "ohos.permission.INTERNET"
      }
    ]
  }
}
```

---

## 四、前后端联调步骤

### 4.1 确保后端服务正常运行

```bash
# 在 e:\Go\harmony 目录下
go run main.go
```

看到输出：`Go backend API server is running on http://localhost:8080`

### 4.2 查看电脑的局域网 IP

**Windows：**
```powershell
ipconfig
```

找到 `IPv4 地址`，比如 `192.168.1.100`。

**Mac/Linux：**
```bash
ifconfig
```

### 4.3 修改 ArkTS 代码中的 IP

把 `http://localhost:8080` 改成 `http://192.168.1.100:8080`  
（用你查到的实际 IP）

### 4.4 运行鸿蒙 App

- 连接真机或启动模拟器
- 点击 DevEco Studio 的 Run 按钮
- 在 App 中点击按钮，观察是否能成功调用 Go API

### 4.5 查看 Go 后端日志

在运行 `go run main.go` 的终端中，会看到请求日志：

```
2025/11/26 10:00:00 Creating user: {ID:3 Username:wangwu Email:wangwu@example.com}
```

---

## 五、常见问题与解决

### 5.1 前端请求超时或连接失败

**原因：**
- 手机和电脑不在同一局域网
- 电脑防火墙阻止了 8080 端口
- IP 地址填错

**解决：**
1. 确保手机和电脑连接同一 WiFi
2. Windows 防火墙添加入站规则，允许 8080 端口
3. 用浏览器访问 `http://192.168.1.100:8080/api/hello`，确认能访问

### 5.2 CORS 跨域错误

**现象：**  
前端报错：`Access-Control-Allow-Origin` 相关错误

**解决：**  
后端代码中已包含 `enableCORS` 中间件，确保所有路由都用了它：

```go
http.HandleFunc("/api/hello", enableCORS(handleHello))
```

### 5.3 JSON 解析失败

**原因：**  
- 前端发送的 JSON 格式不对
- 后端返回的不是合法 JSON

**解决：**
- 检查 `Content-Type: application/json`
- 在 Go 后端打印接收到的数据：`log.Println(r.Body)`
- 在 ArkTS 前端打印响应：`console.info(response.result)`

---

## 六、核心知识点总结

### 6.1 Go 后端部分

1. **`net/http` 标准库**：无需框架即可实现 HTTP 服务器。
2. **`http.HandleFunc`**：注册路由和处理函数。
3. **`json.NewEncoder(w).Encode(data)`**：将 Go 结构体序列化成 JSON 返回。
4. **`json.NewDecoder(r.Body).Decode(&data)`**：解析前端发来的 JSON。
5. **CORS 处理**：必须设置 `Access-Control-Allow-Origin` 等响应头。
6. **并发处理**：Go 的 `http` 包自动为每个请求开启一个 goroutine，天然支持高并发。

### 6.2 ArkTS 前端部分

1. **`@ohos.net.http`**：鸿蒙的网络请求模块。
2. **`http.createHttp()`**：创建 HTTP 请求对象。
3. **`async/await`**：异步处理网络请求。
4. **`JSON.parse(response.result)`**：解析 Go 返回的 JSON 字符串。
5. **网络权限**：必须在 `module.json5` 中声明 `ohos.permission.INTERNET`。

### 6.3 联调要点

1. **IP 地址**：真机测试时必须用局域网 IP，不能用 `localhost`。
2. **端口开放**：确保服务器端口未被防火墙阻止。
3. **日志调试**：
   - Go 后端：`log.Println` 打印请求信息
   - ArkTS 前端：`console.info` 打印响应数据

---

## 七、下一步可以做的优化

1. **错误处理优化**  
   - Go 后端：统一错误码、错误日志记录
   - ArkTS 前端：更友好的错误提示

2. **数据库集成**  
   - Go 后端连接 MySQL / PostgreSQL
   - 使用 `database/sql` 或 GORM

3. **安全性**  
   - HTTPS 加密传输
   - JWT 身份验证
   - 输入验证和防注入

4. **性能优化**  
   - Go 后端连接池
   - 缓存（Redis）
   - 限流和熔断

5. **部署上线**  
   - 编译 Go 二进制文件
   - 部署到云服务器
   - 使用 Nginx 反向代理

---

## 八、参考资源

- Go 官方文档：https://go.dev/doc/
- 鸿蒙开发者文档：https://developer.harmonyos.com/
- HTTP 标准：https://developer.mozilla.org/zh-CN/docs/Web/HTTP
- JSON 格式规范：https://www.json.org/

---

**总结：**  
通过这个项目，你已经掌握了"前后端分离"架构的核心流程：

- Go 提供高性能 RESTful API（服务端）
- ArkTS 调用 API 并展示数据（客户端）
- HTTP + JSON 作为通信协议

这是现代 Web/App 开发的标准模式，也是你继续深入学习微服务、云原生开发的基础。
