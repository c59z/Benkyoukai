package model

import "time"

type Article struct {
	ID           int64      `gorm:"column:id;primaryKey;autoIncrement"`
	Title        string     `gorm:"column:title;size:256;not null"`
	Content      string     `gorm:"column:content;type:longtext;not null"`
	Summary      *string    `gorm:"column:summary;size:1024"`
	CategoryTags string     `gorm:"column:category_tags;size:64;not null"`
	Thumbnail    *string    `gorm:"column:thumbnail;size:256"`
	IsTop        *string    `gorm:"column:is_top;type:char(1);default:0"`
	Status       *string    `gorm:"column:status;type:char(1);default:1"`
	ViewCount    *int64     `gorm:"column:view_count;default:0"`
	LikeCount    *int64     `gorm:"column:like_count;default:0"`
	CreateBy     int64      `gorm:"column:create_by;not null"`
	CreateTime   time.Time  `gorm:"column:create_time;not null"`
	UpdateTime   *time.Time `gorm:"column:update_time"`
	DelFlag      *int32     `gorm:"column:del_flag;default:0"`
}

func (Article) TableName() string {
	return "article"
}
