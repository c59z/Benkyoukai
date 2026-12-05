package service

import (
	"context"
	"errors"

	"benkyou_go/internal/dto/response"
	"benkyou_go/internal/model"
	"benkyou_go/internal/server"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FavoriteService struct{}

func favoriteUser(db *gorm.DB, userID int64, lock bool) error {
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var user model.SysUser
	err := db.Select("id").Take(&user, userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return badRequest("用户不存在")
	}
	return err
}

func (FavoriteService) Add(ctx context.Context, userID, articleID int64) error {
	return server.Instance().DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize additions by user; the legacy favorites table has no composite unique index.
		if err := favoriteUser(tx, userID, true); err != nil {
			return err
		}
		var count int64
		if err := articleQuery(tx).Where("a.id = ?", articleID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return badRequest("文章不存在")
		}
		if err := tx.Model(&model.UserFavorite{}).Where("user_id = ? AND article_id = ?", userID, articleID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return badRequest("您已收藏该文章,无需再次收藏")
		}
		now := chinaNow()
		if err := tx.Create(&model.UserFavorite{UserID: userID, ArticleID: articleID, CreateTime: &now}).Error; err != nil {
			return &BusinessError{Code: 400, Msg: "收藏失败", Data: 0}
		}
		return nil
	})
}

func (FavoriteService) Remove(ctx context.Context, userID, articleID int64) error {
	return server.Instance().DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := favoriteUser(tx, userID, true); err != nil {
			return err
		}
		result := tx.Where("user_id = ? AND article_id = ?", userID, articleID).Delete(&model.UserFavorite{})
		if result.Error != nil {
			return &BusinessError{Code: 400, Msg: "删除失败", Data: 1}
		}
		if result.RowsAffected == 0 {
			return badRequest("您未收藏该文章或该文章不存在")
		}
		return nil
	})
}

func (FavoriteService) List(ctx context.Context, userID int64, page int) ([]response.ArticleVO, error) {
	db := server.Instance().DB.WithContext(ctx)
	if err := favoriteUser(db, userID, false); err != nil {
		return nil, err
	}
	return articleList(articleQuery(db).Joins("JOIN userfavorite uf ON a.id = uf.article_id").
		Where("uf.user_id = ?", userID).Limit(PageSize).Offset((page - 1) * PageSize))
}

func (FavoriteService) IsFavorite(ctx context.Context, userID, articleID int64) (int, error) {
	var count int64
	err := server.Instance().DB.WithContext(ctx).Model(&model.UserFavorite{}).
		Where("user_id = ? AND article_id = ?", userID, articleID).Count(&count).Error
	if err != nil {
		return 0, badRequest("未知错误")
	}
	if count > 0 {
		return 1, nil
	}
	return 0, nil
}
