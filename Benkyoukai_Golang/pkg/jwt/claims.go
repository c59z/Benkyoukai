package jwt

import jwtlib "github.com/golang-jwt/jwt/v5"

// BaseClaims uses the same ID types as model.SysUser.
type BaseClaims struct {
	SessionID string `json:"sid,omitempty"`
	UserID    int64  `json:"user_id"`
	RoleID    int32  `json:"role_id"`
}

type AccessClaims struct {
	BaseClaims
	TokenType string `json:"token_type"`
	jwtlib.RegisteredClaims
}

type RefreshClaims struct {
	UserID    int64  `json:"user_id"`
	TokenType string `json:"token_type"`
	jwtlib.RegisteredClaims
}
