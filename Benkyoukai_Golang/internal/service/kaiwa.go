package service

import (
	"context"
	"errors"

	"benkyou_go/internal/dto/response"
	"benkyou_go/internal/model"
	"benkyou_go/internal/server"
	"gorm.io/gorm"
)

type KaiwaService struct{}

func (KaiwaService) List(ctx context.Context, path *string) ([]response.KaiwaVO, error) {
	db := server.Instance().DB.WithContext(ctx).Model(&model.Kaiwa{})
	query := db.Where("parentId IS NULL")
	if path != nil {
		var node model.Kaiwa
		err := db.Session(&gorm.Session{NewDB: true}).Where("AudioRootDirPath = ?", *path).Take(&node).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, badRequest("文件夹不存在")
		}
		if err != nil {
			return nil, err
		}
		if node.IsFile != nil && *node.IsFile == 1 {
			return nil, badRequest("未文件夹")
		}
		query = server.Instance().DB.WithContext(ctx).Model(&model.Kaiwa{}).Where("parentId = ?", node.ID)
	}
	list := make([]response.KaiwaVO, 0)
	err := query.Select("id, title, description, cover, COALESCE(isFile,0) AS is_file, COALESCE(parentId,0) AS parent_id, AudioRootDirPath AS audio_root_dir_path").Find(&list).Error
	return list, err
}
