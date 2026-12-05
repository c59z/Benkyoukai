package service

import (
	"context"
	"sync"

	"benkyou_go/internal/dto/response"
	"benkyou_go/internal/model"
	"benkyou_go/internal/server"
)

type NotificationService struct{}

func (NotificationService) List(ctx context.Context, userID int64, page int, unread bool) (response.Notifications, error) {
	result := response.Notifications{List: make([]response.NotificationVO, 0)}
	query := server.Instance().DB.WithContext(ctx).Model(&model.NotificationArticle{}).
		Where("target_user_id = ? AND state = 1", userID)
	if unread {
		query = query.Where("is_read = 0")
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return result, err
	}
	result.TotalPages = (count + PageSize - 1) / PageSize
	err := query.Select("id, user_id, target_user_id, article_id, message, is_read, DATE_FORMAT(create_time, '%Y-%m-%d %H:%i:%s') AS create_time").
		Order("id DESC").Limit(PageSize).Offset((page - 1) * PageSize).Find(&result.List).Error
	return result, err
}

// Each connection has its own buffer so a slow client cannot block a database transaction.
var subscribers = struct {
	sync.Mutex
	users map[int64]map[chan string]struct{}
}{users: make(map[int64]map[chan string]struct{})}

func (NotificationService) Subscribe(userID int64) (<-chan string, func()) {
	ch := make(chan string, 32)
	subscribers.Lock()
	if subscribers.users[userID] == nil {
		subscribers.users[userID] = make(map[chan string]struct{})
	}
	subscribers.users[userID][ch] = struct{}{}
	subscribers.Unlock()
	return ch, func() {
		subscribers.Lock()
		defer subscribers.Unlock()
		delete(subscribers.users[userID], ch)
		if len(subscribers.users[userID]) == 0 {
			delete(subscribers.users, userID)
		}
	}
}

func publishNotification(userID int64, message string) {
	subscribers.Lock()
	defer subscribers.Unlock()
	for ch := range subscribers.users[userID] {
		select {
		case ch <- message:
		default:
		}
	}
}
