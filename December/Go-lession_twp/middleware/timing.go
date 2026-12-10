package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func Timing(c *gin.Context) {
	start := time.Now()

	fmt.Println("开始处理请求中.........")

	c.Next()

	elapsed := time.Since(start)

	fmt.Println("请求方法", c.Request.Method)
	fmt.Println("请求路径", c.Request.URL.Path)
	fmt.Println("响应状态", c.Writer.Status())
	fmt.Println("请求耗时", elapsed)
}
