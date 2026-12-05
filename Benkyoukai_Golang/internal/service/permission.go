package service

import (
	"context"

	"benkyou_go/internal/server"
)

func HasPermission(ctx context.Context, userID int64, permission string) (bool, error) {
	var count int64
	err := server.Instance().DB.WithContext(ctx).Table("sys_user_role ur").
		Joins("JOIN sys_role r ON ur.role_id = r.id").
		Joins("JOIN sys_menu_role rm ON r.id = rm.role_id").
		Joins("JOIN sys_menu m ON rm.menu_id = m.id").
		Where("ur.user_id = ? AND m.perm = ? AND r.state = 1", userID, permission).Count(&count).Error
	return count > 0, err
}
