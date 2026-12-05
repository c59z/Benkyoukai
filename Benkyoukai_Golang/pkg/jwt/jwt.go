// Package jwt issues and validates separate access and refresh tokens.
package jwt

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

type Options struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	Issuer        string
	Audience      string
}

type Manager struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
	issuer        string
	audience      string
}

func New(options Options) (*Manager, error) {
	if len(options.AccessSecret) < 32 || len(options.RefreshSecret) < 32 || options.AccessSecret == options.RefreshSecret {
		return nil, errors.New("JWT requires two distinct secrets of at least 32 bytes")
	}
	if options.AccessTTL <= 0 || options.RefreshTTL <= options.AccessTTL || options.Issuer == "" || options.Audience == "" {
		return nil, errors.New("invalid JWT expiry, issuer or audience")
	}
	return &Manager{
		accessSecret: []byte(options.AccessSecret), refreshSecret: []byte(options.RefreshSecret),
		accessTTL: options.AccessTTL, refreshTTL: options.RefreshTTL,
		issuer: options.Issuer, audience: options.Audience,
	}, nil
}

func (j *Manager) AccessTTL() time.Duration {
	return j.accessTTL
}

func (j *Manager) CreateAccessClaims(base BaseClaims) (AccessClaims, error) {
	registered, err := j.registeredClaims(base.UserID, j.accessTTL)
	return AccessClaims{BaseClaims: base, TokenType: "access", RegisteredClaims: registered}, err
}

func (j *Manager) CreateRefreshClaims(userID int64) (RefreshClaims, error) {
	registered, err := j.registeredClaims(userID, j.refreshTTL)
	return RefreshClaims{UserID: userID, TokenType: "refresh", RegisteredClaims: registered}, err
}

func (j *Manager) registeredClaims(userID int64, ttl time.Duration) (jwtlib.RegisteredClaims, error) {
	if userID <= 0 {
		return jwtlib.RegisteredClaims{}, errors.New("invalid user ID")
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return jwtlib.RegisteredClaims{}, err
	}
	now := time.Now()
	return jwtlib.RegisteredClaims{
		Issuer: j.issuer, Subject: strconv.FormatInt(userID, 10), Audience: jwtlib.ClaimStrings{j.audience},
		ExpiresAt: jwtlib.NewNumericDate(now.Add(ttl)), IssuedAt: jwtlib.NewNumericDate(now),
		ID: hex.EncodeToString(id[:]),
	}, nil
}

func (j *Manager) CreateAccessToken(base BaseClaims) (string, error) {
	claims, err := j.CreateAccessClaims(base)
	if err != nil {
		return "", err
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString(j.accessSecret)
}

func (j *Manager) CreateRefreshToken(userID int64) (string, error) {
	claims, err := j.CreateRefreshClaims(userID)
	if err != nil {
		return "", err
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString(j.refreshSecret)
}

func (j *Manager) ParseAccessToken(raw string) (*AccessClaims, error) {
	claims := new(AccessClaims)
	if err := j.parse(raw, claims, j.accessSecret); err != nil {
		return nil, err
	}
	if claims.TokenType != "access" || claims.UserID <= 0 || claims.Subject != strconv.FormatInt(claims.UserID, 10) {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (j *Manager) ParseRefreshToken(raw string) (*RefreshClaims, error) {
	claims := new(RefreshClaims)
	if err := j.parse(raw, claims, j.refreshSecret); err != nil {
		return nil, err
	}
	if claims.TokenType != "refresh" || claims.UserID <= 0 || claims.Subject != strconv.FormatInt(claims.UserID, 10) {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (j *Manager) parse(raw string, claims jwtlib.Claims, secret []byte) error {
	token, err := jwtlib.ParseWithClaims(raw, claims, func(_ *jwtlib.Token) (any, error) {
		return secret, nil
	}, jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}),
		jwtlib.WithIssuer(j.issuer), jwtlib.WithAudience(j.audience),
		jwtlib.WithExpirationRequired(), jwtlib.WithIssuedAt())
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	if !token.Valid {
		return ErrInvalidToken
	}
	return nil
}
