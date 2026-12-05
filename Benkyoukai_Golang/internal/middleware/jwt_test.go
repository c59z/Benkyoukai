package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"benkyou_go/internal/const"
	"benkyou_go/pkg/jwt"
	"benkyou_go/pkg/response"
	"github.com/gin-gonic/gin"
)

func TestJWTAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager, err := jwt.New(jwt.Options{
		AccessSecret: strings.Repeat("a", 32), RefreshSecret: strings.Repeat("b", 32),
		AccessTTL: time.Hour, RefreshTTL: 24 * time.Hour, Issuer: "test", Audience: "test-api",
	})
	if err != nil {
		t.Fatal(err)
	}
	access, err := manager.CreateAccessToken(jwt.BaseClaims{UserID: 42, RoleID: role.NormalID})
	if err != nil {
		t.Fatal(err)
	}
	refresh, err := manager.CreateRefreshToken(42)
	if err != nil {
		t.Fatal(err)
	}
	engine := gin.New()
	active := true
	engine.GET("/private", JWTAuth(manager, func(_ context.Context, claims *jwt.AccessClaims) (bool, error) {
		return active && claims.UserID == 42, nil
	}), func(c *gin.Context) {
		claims, ok := GetClaims(c)
		if !ok || claims.UserID != 42 || claims.RoleID != role.NormalID {
			t.Error("middleware did not store valid claims")
		}
		response.OK(c)
	})
	for _, tc := range []struct {
		name, header, value string
		code                int
	}{
		{"legacy header", "token", access, response.Success},
		{"bearer", "Authorization", "Bearer " + access, response.Success},
		{"reference header", "x-access-token", access, response.Success},
		{"missing", "token", "", response.NeedLogin},
		{"invalid", "token", "invalid", response.NeedLogin},
		{"refresh", "token", refresh, response.NeedLogin},
		{"logged out", "token", access, response.NeedLogin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active = tc.name != "logged out"
			req := httptest.NewRequest(http.MethodGet, "/private", nil)
			req.Header.Set(tc.header, tc.value)
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, req)
			var body response.Response
			if err := json.Unmarshal(out.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if out.Code != http.StatusOK || body.Code != tc.code {
				t.Fatalf("unexpected response: HTTP %d, body %d", out.Code, body.Code)
			}
		})
	}
}
