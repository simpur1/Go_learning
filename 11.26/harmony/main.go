package main

import (
    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default()

    r.GET("/hello", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "Hello from Go backend!",
            "code": 0,
        })
    })

    // 必须监听所有网卡，鸿蒙模拟器才能访问
    r.Run("0.0.0.0:8080")
}
