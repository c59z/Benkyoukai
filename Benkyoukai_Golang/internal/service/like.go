package service

import (
	"context"
	"errors"
	"fmt"

	"benkyou_go/internal/model"
	"benkyou_go/internal/server"
	"gorm.io/gorm"
)

func (ArticleService) IsLike(ctx context.Context, userID, articleID int64) (int, error) {
	var count int64
	err := server.Instance().DB.WithContext(ctx).Model(&model.ArticleLike{}).
		Where("article_id = ? AND user_id = ? AND state = '1'", articleID, userID).Count(&count).Error
	if err != nil {
		return 0, badRequest("error")
	}
	if count > 0 {
		return 1, nil
	}
	return 0, nil
}

func (ArticleService) Like(ctx context.Context, userID, articleID int64) (int, string, error) {
	var targetID int64
	var notification string
	state, message := 1, "点赞成功!"
	err := server.Instance().DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		article, err := lockArticle(tx, articleID, "您要点赞的文章不存在")
		if err != nil {
			return err
		}
		targetID = article.CreateBy
		var like model.ArticleLike
		err = tx.Where("article_id = ? AND user_id = ?", articleID, userID).Take(&like).Error
		first := errors.Is(err, gorm.ErrRecordNotFound)
		if err != nil && !first {
			return err
		}
		if first {
			if err := tx.Create(&model.ArticleLike{ArticleID: articleID, UserID: userID, CreateTime: chinaNow()}).Error; err != nil {
				return &BusinessError{Code: 400, Msg: "点赞失败", Data: 0}
			}
		} else {
			value, failed := "1", "点赞失败"
			if like.State != nil && *like.State == "1" {
				value, state, message, failed = "0", 0, "取消点赞成功!", "取消点赞失败"
			}
			if err := tx.Model(&like).Update("state", value).Error; err != nil {
				return &BusinessError{Code: 400, Msg: failed, Data: 1 - state}
			}
		}
		if userID != targetID {
			if first {
				var user model.SysUser
				if err := tx.Select("username").Take(&user, userID).Error; err != nil {
					return err
				}
				notification = fmt.Sprintf("%s 给你的文章[%s]点赞了", user.Username, article.Title)
				if err := tx.Create(&model.NotificationArticle{UserID: userID, TargetUserID: targetID, ArticleID: articleID, Message: notification, CreateTime: chinaNow()}).Error; err != nil {
					return err
				}
			} else if err := tx.Model(&model.NotificationArticle{}).
				Where("user_id = ? AND target_user_id = ? AND article_id = ?", userID, targetID, articleID).
				Update("state", state).Error; err != nil {
				return err
			}
		}
		// The original mapper counts all records, including cancelled likes.
		var count int64
		if err := tx.Model(&model.ArticleLike{}).Where("article_id = ?", articleID).Count(&count).Error; err != nil {
			return err
		}
		return tx.Model(&article).UpdateColumn("like_count", count).Error
	})
	if err == nil && notification != "" {
		publishNotification(targetID, notification)
	}
	return state, message, err
}
