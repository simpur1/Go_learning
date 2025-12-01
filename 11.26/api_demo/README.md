# API 调用完整示例

完整的前后端API调用示例，包含GET、POST、PUT、DELETE所有基本操作。

---

## 📁 项目结构

```
api_demo/
├── backend/
│   └── main.go          # Go后端API服务器
├── frontend/
│   └── arkts_example.ets  # ArkTS前端调用示例
└── README.md            # 本文档
```

---

## 🚀 快速开始

### 第一步：启动后端服务器

```bash
# 进入后端目录
cd e:\Go\11.26\api_demo\backend

# 运行Go服务器
go run main.go
```

**预期输出：**
```
═══════════════════════════════════════
🚀 API 服务器已启动
═══════════════════════════════════════
🌐 访问地址: http://localhost:8080
═══════════════════════════════════════
📝 可用接口:
  GET    /api/users          - 获取用户列表
  GET    /api/users/{id}     - 获取单个用户
  POST   /api/users/create   - 创建新用户
  PUT    /api/users/{id}     - 更新用户
  DELETE /api/users/{id}     - 删除用户
═══════════════════════════════════════
💡 按 Ctrl+C 停止服务器
═══════════════════════════════════════
```

### 第二步：测试API

你有3种方式测试API：

---

## 🧪 方式1：使用浏览器（最简单）

**直接在浏览器访问：**

1. **获取用户列表**
   ```
   http://localhost:8080/api/users
   ```
   
2. **获取单个用户**
   ```
   http://localhost:8080/api/users/1
   ```

> 注意：浏览器只能测试GET请求，POST/PUT/DELETE需要用其他方式。

---

## 🧪 方式2：使用curl命令（推荐）

### 1. GET - 获取用户列表
```bash
curl http://localhost:8080/api/users
```

**返回：**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "users": [
      {
        "id": 1,
        "username": "zhangsan",
        "email": "zhangsan@example.com",
        "created_at": "2025-11-26T16:30:00Z"
      },
      {
        "id": 2,
        "username": "lisi",
        "email": "lisi@example.com",
        "created_at": "2025-11-26T16:30:00Z"
      }
    ],
    "total": 2
  }
}
```

### 2. GET - 获取单个用户
```bash
curl http://localhost:8080/api/users/1
```

**返回：**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "zhangsan",
    "email": "zhangsan@example.com",
    "created_at": "2025-11-26T16:30:00Z"
  }
}
```

### 3. POST - 创建新用户
```bash
curl -X POST http://localhost:8080/api/users/create \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"wangwu\",\"email\":\"wangwu@example.com\"}"
```

**返回：**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 3,
    "username": "wangwu",
    "email": "wangwu@example.com",
    "created_at": "2025-11-26T16:35:00Z"
  }
}
```

### 4. PUT - 更新用户
```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"zhangsan_updated\",\"email\":\"new_email@example.com\"}"
```

**返回：**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "zhangsan_updated",
    "email": "new_email@example.com",
    "created_at": "2025-11-26T16:30:00Z"
  }
}
```

### 5. DELETE - 删除用户
```bash
curl -X DELETE http://localhost:8080/api/users/2
```

**返回：**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "User deleted successfully"
  }
}
```

---

## 🧪 方式3：使用Postman（图形界面）

1. 打开Postman
2. 新建请求
3. 设置请求方法（GET/POST/PUT/DELETE）
4. 输入URL：`http://localhost:8080/api/users`
5. 如果是POST/PUT，在Body选择raw → JSON，输入数据
6. 点击Send发送请求

**POST请求Body示例：**
```json
{
  "username": "zhaoliu",
  "email": "zhaoliu@example.com"
}
```

---

## 📱 方式4：使用ArkTS前端（鸿蒙App）

### 步骤：

1. **查看电脑IP地址**
   ```bash
   # Windows
   ipconfig
   
   # Mac/Linux
   ifconfig
   ```
   找到你的局域网IP，比如：`192.168.1.100`

2. **修改前端代码**
   
   打开 `frontend/arkts_example.ets`，修改第15行：
   ```typescript
   private baseURL: string = 'http://192.168.1.100:8080';
   // 改成你的实际IP
   ```

3. **将代码复制到鸿蒙项目**
   
   - 打开DevEco Studio
   - 在鸿蒙项目中找到 `entry/src/main/ets/pages/Index.ets`
   - 将 `arkts_example.ets` 的内容复制进去

4. **配置网络权限**
   
   在 `entry/src/main/module.json5` 中添加：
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

5. **运行App**
   
   - 连接真机或启动模拟器
   - 点击Run运行
   - 点击界面上的按钮测试各个API

---

## 📊 API接口说明

### 1. 获取用户列表

- **URL**: `/api/users`
- **方法**: `GET`
- **请求参数**: 无
- **返回示例**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "users": [...],
      "total": 2
    }
  }
  ```

### 2. 获取单个用户

- **URL**: `/api/users/{id}`
- **方法**: `GET`
- **请求参数**: URL路径中的用户ID
- **返回示例**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "username": "zhangsan",
      "email": "zhangsan@example.com"
    }
  }
  ```

### 3. 创建用户

- **URL**: `/api/users/create`
- **方法**: `POST`
- **请求头**: `Content-Type: application/json`
- **请求Body**:
  ```json
  {
    "username": "wangwu",
    "email": "wangwu@example.com"
  }
  ```
- **返回示例**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 3,
      "username": "wangwu",
      "email": "wangwu@example.com"
    }
  }
  ```

### 4. 更新用户

- **URL**: `/api/users/{id}`
- **方法**: `PUT`
- **请求头**: `Content-Type: application/json`
- **请求Body**:
  ```json
  {
    "username": "new_username",
    "email": "new_email@example.com"
  }
  ```
- **返回示例**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "username": "new_username",
      "email": "new_email@example.com"
    }
  }
  ```

### 5. 删除用户

- **URL**: `/api/users/{id}`
- **方法**: `DELETE`
- **请求参数**: URL路径中的用户ID
- **返回示例**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "message": "User deleted successfully"
    }
  }
  ```

---

## ❗ 常见问题

### 1. 前端请求超时/连接失败

**问题**：手机App无法连接到后端

**解决**：
- 确保手机和电脑在同一WiFi
- 检查电脑防火墙，允许8080端口
- 将前端代码中的IP改成电脑的实际局域网IP

### 2. CORS跨域错误

**问题**：浏览器控制台报CORS错误

**解决**：后端代码已包含CORS处理，确保每个接口都调用了`enableCORS`函数

### 3. 404 Not Found

**问题**：访问API返回404

**解决**：
- 检查URL是否正确
- 确保后端服务器正在运行
- 检查是否有拼写错误

### 4. 400 Bad Request

**问题**：创建/更新用户时返回400

**解决**：
- 检查请求Body的JSON格式是否正确
- 确保Content-Type是`application/json`
- 检查必填字段是否都提供了

---

## 🎯 学习要点

通过这个示例，你应该掌握：

1. **后端API的基本结构**
   - 路由注册（URL和函数绑定）
   - 请求处理（解析参数、处理逻辑、返回响应）
   - 统一响应格式

2. **前端调用API的方法**
   - 使用`http.createHttp()`创建请求
   - 使用`await`等待响应
   - 使用`JSON.parse()`解析响应数据

3. **HTTP方法的使用**
   - GET：查询
   - POST：创建
   - PUT：更新
   - DELETE：删除

4. **错误处理**
   - 检查响应状态码
   - 处理各种错误情况
   - 给用户友好的提示

---

## 📚 下一步学习

掌握了这个示例后，可以继续学习：

1. **数据库集成**：用MySQL存储数据
2. **JWT认证**：实现用户登录
3. **Gin框架**：更简洁的路由和中间件
4. **参数验证**：自动验证请求参数
5. **文件上传**：处理图片等文件

---

## 💡 提示

- 这是最基础的API示例，实际项目需要添加更多功能（认证、数据库、错误处理等）
- 建议先把这个示例跑通，理解流程，再学习更复杂的内容
- 有任何问题随时查看控制台日志（后端）和DevEco Studio日志（前端）

---

**祝你学习顺利！🚀**
