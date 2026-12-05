package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"

	role "benkyou_go/internal/const"
	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/model"

	"benkyou_go/internal/server"
	"benkyou_go/pkg/hash"
	"benkyou_go/pkg/jwt"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserService struct{}

var ErrUsernameTaken = errors.New("该用户已存在")
var ErrInvalidCredentials = errors.New("用户名或密码错误")

func (u *UserService) Register(ctx context.Context, req request.Register) error {
	passwordHash, err := hash.BcryptHash(req.Password)
	if err != nil {
		return err
	}
	user := model.SysUser{
		Username: req.Username,
		Password: passwordHash,
		RoleID:   role.NormalID,
	}
	err = server.Instance().DB.WithContext(ctx).Create(&user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrUsernameTaken
	}
	return err
}

func sessionKey(userID int64) string {
	return "userid:" + strconv.FormatInt(userID, 10)
}

func sessionID(claims *jwt.AccessClaims) string {
	if claims.SessionID == "" {
		// Sessions opened before sid was introduced stored the decimal user ID.
		return strconv.FormatInt(claims.UserID, 10)
	}
	return claims.SessionID
}

func HasUserSession(ctx context.Context, claims *jwt.AccessClaims) (bool, error) {
	id, err := server.Instance().Redis.Get(ctx, sessionKey(claims.UserID)).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	return id == sessionID(claims), err
}

var deleteSession = redis.NewScript(`
	if redis.call("GET", KEYS[1]) == ARGV[1] then
		return redis.call("DEL", KEYS[1])
	end
	return 0`)

func (u *UserService) Logout(ctx context.Context, claims *jwt.AccessClaims) error {
	return deleteSession.Run(ctx, server.Instance().Redis, []string{sessionKey(claims.UserID)}, sessionID(claims)).Err()
}

func (u *UserService) Login(ctx context.Context, req request.Login) (string, error) {
	s := server.Instance()
	var token string
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.SysUser
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("username = ?", req.Username).Take(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalidCredentials
		}
		if err != nil {
			return err
		}
		if !hash.BcryptCheck(req.Password, user.Password) {
			return ErrInvalidCredentials
		}
		token, err = createSession(ctx, user)
		return err
	})
	return token, err
}

func createSession(ctx context.Context, user model.SysUser) (string, error) {
	s := server.Instance()
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	key := sessionKey(user.ID)
	ttl := s.JWT.AccessTTL()
	// Devices share a session until logout. A subsequent login starts a new one.
	tx := s.Redis.TxPipeline()
	tx.SetNX(ctx, key, hex.EncodeToString(nonce[:]), ttl)
	id := tx.GetEx(ctx, key, ttl)
	if _, err := tx.Exec(ctx); err != nil {
		return "", err
	}
	return s.JWT.CreateAccessToken(jwt.BaseClaims{
		SessionID: id.Val(),
		UserID:    user.ID,
		RoleID:    user.RoleID,
	})
}
