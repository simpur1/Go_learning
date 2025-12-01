package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ==================== 数据模型 ====================

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 模拟数据库（实际项目中应该用MySQL）
var users = []User{
	{ID: 1, Username: "zhangsan", Email: "zhangsan@example.com", CreatedAt: time.Now()},
	{ID: 2, Username: "lisi", Email: "lisi@example.com", CreatedAt: time.Now()},
}
var nextID = 3

// ==================== 工具函数 ====================

// 返回成功响应
func successResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// 返回错误响应
func errorResponse(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(Response{
		Code:    code,
		Message: message,
	})
}

// CORS跨域处理
func enableCORS(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return true
	}
	return false
}

// ==================== API处理函数 ====================

// 1. GET /api/users - 获取用户列表
func handleGetUsers(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodGet {
		errorResponse(w, 405, "Method not allowed")
		return
	}

	successResponse(w, map[string]interface{}{
		"users": users,
		"total": len(users),
	})
}

// 2. GET /api/users/{id} - 获取单个用户
func handleGetUserByID(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodGet {
		errorResponse(w, 405, "Method not allowed")
		return
	}

	// 从URL中提取ID：/api/users/123
	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(path)
	if err != nil {
		errorResponse(w, 400, "Invalid user ID")
		return
	}

	// 查找用户
	for _, user := range users {
		if user.ID == id {
			successResponse(w, user)
			return
		}
	}

	errorResponse(w, 404, "User not found")
}

// 3. POST /api/users - 创建用户
func handleCreateUser(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodPost {
		errorResponse(w, 405, "Method not allowed")
		return
	}

	// 解析请求体
	var newUser struct {
		Username string `json:"username"`
		Email    string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		errorResponse(w, 400, "Invalid request body")
		return
	}

	// 验证参数
	if newUser.Username == "" || newUser.Email == "" {
		errorResponse(w, 400, "Username and email are required")
		return
	}

	// 创建用户
	user := User{
		ID:        nextID,
		Username:  newUser.Username,
		Email:     newUser.Email,
		CreatedAt: time.Now(),
	}
	nextID++
	users = append(users, user)

	log.Printf("Created user: %+v", user)
	successResponse(w, user)
}

// 4. PUT /api/users/{id} - 更新用户
func handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodPut {
		errorResponse(w, 405, "Method not allowed")
		return
	}

	// 从URL中提取ID
	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(path)
	if err != nil {
		errorResponse(w, 400, "Invalid user ID")
		return
	}

	// 解析请求体
	var updateData struct {
		Username string `json:"username"`
		Email    string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		errorResponse(w, 400, "Invalid request body")
		return
	}

	// 查找并更新用户
	for i, user := range users {
		if user.ID == id {
			if updateData.Username != "" {
				users[i].Username = updateData.Username
			}
			if updateData.Email != "" {
				users[i].Email = updateData.Email
			}

			log.Printf("Updated user: %+v", users[i])
			successResponse(w, users[i])
			return
		}
	}

	errorResponse(w, 404, "User not found")
}

// 5. DELETE /api/users/{id} - 删除用户
func handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodDelete {
		errorResponse(w, 405, "Method not allowed")
		return
	}

	// 从URL中提取ID
	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(path)
	if err != nil {
		errorResponse(w, 400, "Invalid user ID")
		return
	}

	// 查找并删除用户
	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			log.Printf("Deleted user ID: %d", id)
			successResponse(w, map[string]string{
				"message": "User deleted successfully",
			})
			return
		}
	}

	errorResponse(w, 404, "User not found")
}

// ==================== 主函数 ====================

func main() {
	// 注册路由
	http.HandleFunc("/api/users", handleGetUsers)
	http.HandleFunc("/api/users/create", handleCreateUser)
	http.HandleFunc("/api/users/", func(w http.ResponseWriter, r *http.Request) {
		// 根据请求方法分发到不同处理函数
		switch r.Method {
		case http.MethodGet:
			handleGetUserByID(w, r)
		case http.MethodPut:
			handleUpdateUser(w, r)
		case http.MethodDelete:
			handleDeleteUser(w, r)
		default:
			errorResponse(w, 405, "Method not allowed")
		}
	})

	// 启动服务器
	port := ":8080"
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("🚀 API 服务器已启动")
	fmt.Println("═══════════════════════════════════════")
	fmt.Printf("🌐 访问地址: http://localhost%s\n", port)
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("📝 可用接口:")
	fmt.Println("  GET    /api/users          - 获取用户列表")
	fmt.Println("  GET    /api/users/{id}     - 获取单个用户")
	fmt.Println("  POST   /api/users/create   - 创建新用户")
	fmt.Println("  PUT    /api/users/{id}     - 更新用户")
	fmt.Println("  DELETE /api/users/{id}     - 删除用户")
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("💡 按 Ctrl+C 停止服务器")
	fmt.Println("═══════════════════════════════════════\n")

	log.Fatal(http.ListenAndServe(port, nil))
}
