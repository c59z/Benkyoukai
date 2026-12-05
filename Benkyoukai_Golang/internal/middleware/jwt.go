package middleware

import (
	"context"
	"strings"

	"benkyou_go/pkg/jwt"
	"benkyou_go/pkg/response"
	"github.com/gin-gonic/gin"
)

const claimsKey = "benkyoukai.jwt.claims"

func AnonymousOnly(manager *jwt.Manager, hasSession func(context.Context, *jwt.AccessClaims) (bool, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := accessToken(c)
		if token != "" {
			claims, err := manager.ParseAccessToken(token)
			if err == nil {
				active, err := hasSession(c.Request.Context(), claims)
				if err != nil {
					response.FailWithMessage("登录状态检查失败", c)
					c.Abort()
					return
				}
				if active {
					response.NoPermission(c)
					c.Abort()
					return
				}
			}
		}
		c.Next()
	}
}

func JWTAuth(manager *jwt.Manager, hasSession func(context.Context, *jwt.AccessClaims) (bool, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := accessToken(c)
		if token == "" {
			response.NoAuth(c)
			c.Abort()
			return
		}
		claims, err := manager.ParseAccessToken(token)
		if err != nil {
			response.NoAuth(c)
			c.Abort()
			return
		}
		active, err := hasSession(c.Request.Context(), claims)
		if err != nil {
			response.FailWithMessage("登录状态检查失败", c)
			c.Abort()
			return
		}
		if !active {
			response.NoAuth(c)
			c.Abort()
			return
		}
		c.Set(claimsKey, claims)
		c.Next()
	}
}

func accessToken(c *gin.Context) string {
	if header := c.GetHeader("Authorization"); header != "" {
		parts := strings.Fields(header)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return parts[1]
		}
		return ""
	}
	// The original Benkyoukai frontend sends a plain `token` header.
	if token := strings.TrimSpace(c.GetHeader("token")); token != "" {
		return token
	}
	return strings.TrimSpace(c.GetHeader("x-access-token"))
}

func GetClaims(c *gin.Context) (*jwt.AccessClaims, bool) {
	value, ok := c.Get(claimsKey)
	if !ok {
		return nil, false
	}
	claims, ok := value.(*jwt.AccessClaims)
	return claims, ok && claims != nil
}
