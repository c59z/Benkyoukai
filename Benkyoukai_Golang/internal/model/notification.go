package model

import "time"

// NotificationArticle is the replacement schema inferred from the Java mapper.
type NotificationArticle struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	UserID       int64     `gorm:"not null"`
	TargetUserID int64     `gorm:"not null;index:notification_target_state,priority:1"`
	ArticleID    int64     `gorm:"not null"`
	Message      string    `gorm:"type:text;not null"`
	IsRead       int32     `gorm:"not null;default:0"`
	CreateTime   time.Time `gorm:"type:datetime;not null"`
	State        int32     `gorm:"not null;default:1;index:notification_target_state,priority:2"`
}

func (NotificationArticle) TableName() string { return "notificationarticle" }
