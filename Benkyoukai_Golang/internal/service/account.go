package service

import (
	"context"
	"unicode/utf8"

	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/dto/response"
	"benkyou_go/internal/model"
	"benkyou_go/internal/server"
	"benkyou_go/pkg/hash"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (AccountService) ChangePassword(ctx context.Context, userID int64, req request.ChangePassword) error {
	if utf8.RuneCountInString(req.Password) < 6 {
		return badRequest("新密码长度不能小于6")
	}
	if req.Password != req.Confirm {
		return badRequest("两次密码不一致")
	}
	s := server.Instance()
	password, err := hash.BcryptHash(req.Password)
	if err != nil {
		return badRequest("修改密码失败")
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.SysUser
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&user, userID).Error; err != nil {
			return err
		}
		if !hash.BcryptCheck(req.PasswordOld, user.Password) {
			return badRequest("原密码错误")
		}
		if err := tx.Model(&user).Updates(map[string]any{"password": password, "updateDate": chinaNow()}).Error; err != nil {
			return badRequest("修改密码失败")
		}
		// Revoke every device before the password change is committed.
		return s.Redis.Del(ctx, sessionKey(userID)).Err()
	})
}

func (AccountService) Update(ctx context.Context, userID int64, req request.UpdateUserInfo) error {
	result := server.Instance().DB.WithContext(ctx).Model(&model.SysUser{}).Where("id = ?", userID).
		Updates(map[string]any{"nickname": req.Nickname, "email": req.Email, "sex": req.Sex, "updateDate": chinaNow()})
	if result.Error != nil {
		return badRequest("修改失败")
	}
	return nil
}

func (AccountService) SaveAvatar(ctx context.Context, userID int64, name string) error {
	if _, err := ownedFile(userID, name, true); err != nil {
		return err
	}
	result := server.Instance().DB.WithContext(ctx).Model(&model.SysUser{}).Where("id = ?", userID).
		Updates(map[string]any{"avatar": imageURL(name, true), "updateDate": chinaNow()})
	if result.Error != nil {
		return &BusinessError{Code: 200, Msg: "更换头像失败"}
	}
	return nil
}
