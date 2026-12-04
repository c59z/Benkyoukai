package jwt

import (
	role "benkyou_go/internal/const"
	"errors"
	"strings"
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

func testManager(t *testing.T) *Manager {
	t.Helper()
	m, err := New(Options{
		AccessSecret: strings.Repeat("a", 32), RefreshSecret: strings.Repeat("b", 32),
		AccessTTL: time.Hour, RefreshTTL: 7 * 24 * time.Hour, Issuer: "test", Audience: "test-api",
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestAccessAndRefreshTokens(t *testing.T) {
	m := testManager(t)
	base := BaseClaims{UserID: 1<<40 + 3, RoleID: role.NormalID}
	access, err := m.CreateAccessToken(base)
	if err != nil {
		t.Fatal(err)
	}
	refresh, err := m.CreateRefreshToken(base.UserID)
	if err != nil {
		t.Fatal(err)
	}
	ac, err := m.ParseAccessToken(access)
	if err != nil || ac.BaseClaims != base {
		t.Fatalf("access claims: %v", err)
	}
	rc, err := m.ParseRefreshToken(refresh)
	if err != nil || rc.UserID != base.UserID || !rc.ExpiresAt.After(ac.ExpiresAt.Time) {
		t.Fatalf("refresh claims: %v", err)
	}
	if _, err := m.ParseAccessToken(refresh); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("refresh token was accepted as an access token")
	}
	if _, err := m.ParseRefreshToken(access); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("access token was accepted as a refresh token")
	}
}

func TestRejectInvalidAccessClaims(t *testing.T) {
	m := testManager(t)
	base := BaseClaims{UserID: 1, RoleID: role.AdminID}
	cases := []struct {
		name   string
		change func(*AccessClaims)
		method jwtlib.SigningMethod
	}{
		{"expired", func(c *AccessClaims) { c.ExpiresAt = jwtlib.NewNumericDate(time.Now().Add(-time.Minute)) }, jwtlib.SigningMethodHS256},
		{"missing expiration", func(c *AccessClaims) { c.ExpiresAt = nil }, jwtlib.SigningMethodHS256},
		{"wrong issuer", func(c *AccessClaims) { c.Issuer = "other" }, jwtlib.SigningMethodHS256},
		{"wrong audience", func(c *AccessClaims) { c.Audience = jwtlib.ClaimStrings{"other"} }, jwtlib.SigningMethodHS256},
		{"wrong subject", func(c *AccessClaims) { c.Subject = "123" }, jwtlib.SigningMethodHS256},
		{"wrong token type", func(c *AccessClaims) { c.TokenType = "refresh" }, jwtlib.SigningMethodHS256},
		{"wrong signing algorithm", func(c *AccessClaims) {}, jwtlib.SigningMethodHS384},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claims, err := m.CreateAccessClaims(base)
			if err != nil {
				t.Fatal(err)
			}
			tc.change(&claims)
			token, err := jwtlib.NewWithClaims(tc.method, claims).SignedString(m.accessSecret)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := m.ParseAccessToken(token); !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("invalid token accepted: %v", err)
			}
		})
	}
}
