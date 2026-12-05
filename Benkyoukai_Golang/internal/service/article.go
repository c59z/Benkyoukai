package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	role "benkyou_go/internal/const"
	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/dto/response"
	"benkyou_go/internal/model"
	"benkyou_go/internal/server"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const PageSize = 10

const articleColumns = "a.id, a.title, a.summary, a.category_tags, a.thumbnail, a.is_top, a.status, a.view_count, a.like_count, a.create_by, DATE_FORMAT(a.create_time, '%Y-%m-%d %H:%i:%s') AS create_time"
const visibleArticle = "a.status = '1' AND a.del_flag = 0"

type ArticleService struct{}

func chinaNow() time.Time {
	return time.Now().In(time.FixedZone("GMT+8", 8*60*60))
}

func articleQuery(db *gorm.DB) *gorm.DB {
	return db.Table("article AS a").Joins("JOIN sys_user u ON u.id = a.create_by").Where(visibleArticle)
}

func articleList(query *gorm.DB) ([]response.ArticleVO, error) {
	list := make([]response.ArticleVO, 0)
	err := query.Select(articleColumns + ", u.avatar").Find(&list).Error
	return list, err
}

func (ArticleService) List(ctx context.Context, page int, userID *int64) ([]response.ArticleVO, error) {
	query := articleQuery(server.Instance().DB.WithContext(ctx))
	if userID != nil {
		query = query.Where("a.create_by = ?", *userID)
	}
	return articleList(query.Order("a.id DESC").Limit(PageSize).Offset((page - 1) * PageSize))
}

func (ArticleService) Search(ctx context.Context, keyword string) ([]response.ArticleVO, error) {
	like := "%" + keyword + "%"
	return articleList(articleQuery(server.Instance().DB.WithContext(ctx)).
		Where("(a.content LIKE ? OR a.summary LIKE ? OR a.category_tags LIKE ? OR a.title LIKE ?)", like, like, like, like).
		Order("a.id DESC"))
}

func (ArticleService) Count(ctx context.Context) (int64, error) {
	var count int64
	err := server.Instance().DB.WithContext(ctx).Table("article AS a").Where(visibleArticle).Count(&count).Error
	return count, err
}

func (ArticleService) All(ctx context.Context) ([]response.ArticleDetail, error) {
	list := make([]response.ArticleDetail, 0)
	err := server.Instance().DB.WithContext(ctx).Table("article AS a").
		Select(articleColumns + ", a.content, DATE_FORMAT(a.update_time, '%Y-%m-%d %H:%i:%s') AS update_time, a.del_flag").
		Find(&list).Error
	return list, err
}

func (ArticleService) Detail(ctx context.Context, id int64) (response.ArticleDetail, error) {
	var detail response.ArticleDetail
	err := articleQuery(server.Instance().DB.WithContext(ctx)).
		Select(articleColumns+", a.content, u.avatar, u.username, u.nickname").
		Where("a.id = ?", id).Take(&detail).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = badRequest("文章不存在")
	}
	return detail, err
}

func (ArticleService) Recommend(ctx context.Context) ([]response.ArticleVO, error) {
	s := server.Instance()
	const key = "RandomRecommend:go"
	var list []response.ArticleVO
	if cached, err := s.Redis.Get(ctx, key).Bytes(); err == nil && json.Unmarshal(cached, &list) == nil && list != nil {
		return list, nil
	}
	list, err := articleList(articleQuery(s.DB.WithContext(ctx)).Order("RAND()").Limit(4))
	if err != nil {
		return nil, err
	}
	now := chinaNow()
	next := time.Date(now.Year(), now.Month(), now.Day(), 4, 0, 0, 0, now.Location())
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	if data, err := json.Marshal(list); err == nil {
		s.Redis.Set(ctx, key, data, next.Sub(now))
	}
	return list, nil
}

func (ArticleService) Post(ctx context.Context, userID int64, req request.PostedArticle) error {
	if !req.Valid() {
		return badRequest("发布失败")
	}
	article := model.Article{Title: *req.Title, Content: *req.Content, Summary: req.Summary,
		CategoryTags: *req.CategoryTags, Thumbnail: req.Thumbnail, CreateBy: userID, CreateTime: chinaNow()}
	if err := server.Instance().DB.WithContext(ctx).Create(&article).Error; err != nil {
		return badRequest("发布失败")
	}
	return nil
}

func (ArticleService) Update(ctx context.Context, userID int64, req request.PostedArticle) error {
	if !req.Valid() {
		return badRequest("标题,正文,标签不能为空")
	}
	db := server.Instance().DB.WithContext(ctx)
	return db.Transaction(func(tx *gorm.DB) error {
		article, err := lockArticle(tx, int64(req.ID), "原文章不存在")
		if err != nil {
			return err
		}
		if article.CreateBy != userID {
			return badRequest("非本人发布的文章")
		}
		if err := tx.Model(&article).Updates(map[string]any{
			"title": *req.Title, "content": *req.Content, "summary": req.Summary,
			"category_tags": *req.CategoryTags, "thumbnail": req.Thumbnail, "update_time": chinaNow(),
		}).Error; err != nil {
			return badRequest("修改失败")
		}
		return nil
	})
}

func (ArticleService) Delete(ctx context.Context, userID, id int64) error {
	return server.Instance().DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		article, err := lockArticle(tx, id, "您要删除的文章不存在")
		if err != nil {
			return err
		}
		if article.CreateBy != userID {
			var user model.SysUser
			if err := tx.Select("role_id").Take(&user, userID).Error; err != nil {
				return err
			}
			if user.RoleID != role.AdminID {
				return badRequest("这不是您发布的文章,无法删除")
			}
		}
		if err := tx.Model(&article).Update("del_flag", 1).Error; err != nil {
			return badRequest("删除文章失败")
		}
		return nil
	})
}

func (ArticleService) Viewed(ctx context.Context, id int64) error {
	result := server.Instance().DB.WithContext(ctx).Model(&model.Article{}).
		Where("id = ? AND status = '1' AND del_flag = 0", id).
		UpdateColumn("view_count", gorm.Expr("COALESCE(view_count, 0) + 1"))
	if result.Error != nil {
		return badRequest("viewed error")
	}
	if result.RowsAffected == 0 {
		return badRequest("文章不存在")
	}
	return nil
}

func lockArticle(tx *gorm.DB, id int64, missing string) (model.Article, error) {
	var article model.Article
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND status = '1' AND del_flag = 0", id).Take(&article).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = badRequest(missing)
	}
	return article, err
}
