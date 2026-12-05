package service

import (
	"benkyou_go/internal/dto/response"
	"benkyou_go/internal/model"
	"benkyou_go/internal/server"
	"context"
)

type AccountService struct{}

func (s AccountService) GetUserInfo(ctx context.Context, userID int64) (response.GetUserInfo, error) {
	var userVo response.GetUserInfo
	db := server.Instance().DB
	err := db.WithContext(ctx).Model(&model.SysUser{}).
		Select("id, username, nickname, email, sex, avatar, DATE_FORMAT(createDate, '%Y-%m-%d %H:%i:%s') AS create_date, DATE_FORMAT(updateDate, '%Y-%m-%d %H:%i:%s') AS update_date").
		Where("id = ?", userID).Take(&userVo).Error
	return userVo, err
}
