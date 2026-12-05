package response

type NotificationVO struct {
	ID           int64   `json:"id"`
	UserID       int64   `json:"userId"`
	TargetUserID int64   `json:"targetUserId"`
	ArticleID    int64   `json:"articleId"`
	Message      string  `json:"message"`
	IsRead       int32   `json:"isRead"`
	CreateTime   *string `json:"createTime"`
}

type Notifications struct {
	List       []NotificationVO `json:"list"`
	TotalPages int64            `json:"totalPages"`
}
