package service

import (
	"context"

	role "benkyou_go/internal/const"
	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/model"

	"benkyou_go/internal/server"
	"benkyou_go/pkg/hash"
)

type UserService struct{}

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
	return server.Instance().DB.WithContext(ctx).Create(&user).Error
}
