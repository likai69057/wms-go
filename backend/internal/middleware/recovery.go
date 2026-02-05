package middleware

import (
	"log"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/response"
)

// Recovery middleware recovers from panics and returns a 500 error
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v\n%s", err, debug.Stack())
				response.InternalError(c, "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}
