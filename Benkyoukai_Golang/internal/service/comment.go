package service

import (
	"context"
	"errors"
	"sort"

	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/dto/response"
	"benkyou_go/internal/model"
	"benkyou_go/internal/server"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (ArticleService) AddComment(ctx context.Context, userID int64, req request.Comment, reply bool) error {
	if req.Content == nil && !reply {
		return badRequest("评论的内容不能为空")
	}
	missing, failed := "要评论的文章不存在", "评论失败!"
	if reply {
		missing, failed = "要回复的评论所在的文章不存在", "回复失败!"
	}
	return server.Instance().DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockArticle(tx, int64(req.ArticleID), missing); err != nil {
			return err
		}
		comment := model.Comment{ArticleID: int64(req.ArticleID), UserID: userID, CreateTime: chinaNow()}
		if reply {
			var parent model.Comment
			if req.ParentID == nil {
				return badRequest("要回复的评论不存在")
			}
			err := tx.Where("id = ? AND article_id = ? AND state = '1'", *req.ParentID, req.ArticleID).Take(&parent).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return badRequest("要回复的评论不存在")
			}
			if err != nil {
				return err
			}
			comment.ParentID = &parent.ID
		}
		if req.Content == nil {
			return badRequest(failed)
		}
		comment.Content = *req.Content
		if err := tx.Create(&comment).Error; err != nil {
			return badRequest(failed)
		}
		return nil
	})
}

func (ArticleService) Comments(ctx context.Context, articleID int64) ([]response.CommentVO, error) {
	db := server.Instance().DB.WithContext(ctx)
	var count int64
	if err := articleQuery(db).Where("a.id = ?", articleID).Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, badRequest("文章不存在或已被删除")
	}
	var rows []response.CommentVO
	err := db.Table("comment c").Joins("LEFT JOIN sys_user u ON u.id = c.user_id").
		Select("c.id, c.parent_id, c.content, c.user_id, u.username, u.nickname, u.avatar, DATE_FORMAT(c.create_time, '%Y-%m-%d %H:%i:%s') AS create_time, (SELECT COUNT(*) FROM commentlike cl WHERE cl.comment_id = c.id) AS like_count").
		Where("c.article_id = ? AND (c.parent_id IS NOT NULL OR c.state = '1')", articleID).
		Order("c.create_time, c.id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	children := make(map[int64][]response.CommentVO)
	roots := make([]response.CommentVO, 0)
	for _, row := range rows {
		if row.ParentID == nil {
			roots = append(roots, row)
		} else {
			children[*row.ParentID] = append(children[*row.ParentID], row)
		}
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].ID > roots[j].ID })
	seen := make(map[int64]bool)
	var build func(response.CommentVO) response.CommentVO
	build = func(row response.CommentVO) response.CommentVO {
		seen[row.ID] = true
		row.Replies = make([]response.CommentVO, 0)
		for _, child := range children[row.ID] {
			if !seen[child.ID] {
				row.Replies = append(row.Replies, build(child))
			}
		}
		return row
	}
	for i := range roots {
		roots[i] = build(roots[i])
	}
	return roots, nil
}

func (ArticleService) LikeComment(ctx context.Context, userID, id int64) (string, error) {
	message := "点赞评论成功!"
	err := server.Instance().DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var comment model.Comment
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND state = '1'", id).Take(&comment).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("您要点赞的评论不存在")
		}
		if err != nil {
			return err
		}
		var like model.CommentLike
		err = tx.Where("comment_id = ? AND user_id = ?", id, userID).Take(&like).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := tx.Create(&model.CommentLike{CommentID: id, UserID: userID, CreateTime: chinaNow()}).Error; err != nil {
				return &BusinessError{Code: 200, Msg: "点赞评论失败!"}
			}
			return nil
		}
		if err != nil {
			return err
		}
		state, failed := "1", "点赞评论失败"
		if like.State != nil && *like.State == "1" {
			state, message, failed = "0", "取消点赞评论成功!", "取消点赞评论失败"
		}
		if err := tx.Model(&like).Update("state", state).Error; err != nil {
			return badRequest(failed)
		}
		return nil
	})
	return message, err
}
