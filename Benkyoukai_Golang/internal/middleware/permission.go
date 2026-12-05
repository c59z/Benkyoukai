package middleware

import (
	"context"

	"benkyou_go/pkg/response"
	"github.com/gin-gonic/gin"
)

func RequirePermission(check func(context.Context, int64, string) (bool, error), permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := GetClaims(c)
		if !ok {
			response.NoAuth(c)
			c.Abort()
			return
		}
		allowed, err := check(c.Request.Context(), claims.UserID, permission)
		if err != nil {
			response.FailWithMessage("权限检查失败", c)
			c.Abort()
			return
		}
		if !allowed {
			response.NoPermission(c)
			c.Abort()
			return
		}
		c.Next()
	}
}
