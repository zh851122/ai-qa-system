package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		errorMessage := c.Errors.ByType(gin.ErrorTypePrivate).String()

		if query != "" {
			path = path + "?" + query
		}

		// 记录请求日志
		if statusCode >= 400 {
			gin.Default().Errorf("[GIN] %3d | %13v | %15s | %-7s %s | %s",
				statusCode,
				latency,
				clientIP,
				method,
				path,
				errorMessage,
			)
		} else {
			gin.Default().Infof("[GIN] %3d | %13v | %15s | %-7s %s",
				statusCode,
				latency,
				clientIP,
				method,
				path,
			)
		}
	}
}

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// Recovery 恢复中间件
func Recovery() gin.HandlerFunc {
	return gin.Recovery()
}

// RateLimit 限流中间件（简单的内存限流）
func RateLimit(limit int) gin.HandlerFunc {
	requests := make(map[string][]time.Time)
	var mutex sync.Mutex

	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		now := time.Now()

		mutex.Lock()
		defer mutex.Unlock()

		// 清理过期请求
		windowStart := now.Add(-1 * time.Minute)
		var validRequests []time.Time
		for _, t := range requests[clientIP] {
			if t.After(windowStart) {
				validRequests = append(validRequests, t)
			}
		}
		requests[clientIP] = validRequests

		// 检查是否超过限制
		if len(requests[clientIP]) >= limit {
			c.JSON(429, gin.H{
				"error": "请求频率过高，请稍后再试",
			})
			c.Abort()
			return
		}

		// 记录当前请求
		requests[clientIP] = append(requests[clientIP], now)
		c.Next()
	}
}

// Auth 认证中间件（简单示例）
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(401, gin.H{
				"error": "未提供认证令牌",
			})
			c.Abort()
			return
		}

		// 这里可以添加更复杂的认证逻辑
		// 例如验证JWT令牌等

		c.Next()
	}
}

// Metrics 指标中间件
func Metrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		c.Next()
		
		latency := time.Since(start).Seconds()
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path

		// 这里可以集成Prometheus等监控系统
		// 记录请求耗时、状态码等指标
		_ = latency
		_ = status
		_ = method
		_ = path
	}
}