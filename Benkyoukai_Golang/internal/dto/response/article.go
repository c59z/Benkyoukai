package response

type ArticleVO struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	Summary      *string `json:"summary"`
	CategoryTags string  `json:"categoryTags"`
	Thumbnail    *string `json:"thumbnail"`
	IsTop        *string `json:"isTop"`
	Status       *string `json:"status"`
	ViewCount    *int64  `json:"viewCount"`
	LikeCount    *int64  `json:"likeCount"`
	CreateBy     int64   `json:"createBy"`
	Avatar       *string `json:"avatar"`
	CreateTime   *string `json:"createTime"`
}

type ArticleDetail struct {
	ArticleVO
	Content    string  `json:"content"`
	Username   *string `json:"username"`
	Nickname   *string `json:"nickname"`
	UpdateTime *string `json:"updateTime"`
	DelFlag    *int32  `json:"delFlag"`
}

type CommentVO struct {
	ID         int64       `json:"id"`
	ParentID   *int64      `json:"parentId"`
	Content    string      `json:"content"`
	UserID     int64       `json:"userId"`
	Username   *string     `json:"username"`
	Nickname   *string     `json:"nickname"`
	Avatar     *string     `json:"avatar"`
	Replies    []CommentVO `json:"replies" gorm:"-"`
	LikeCount  int32       `json:"likeCount"`
	CreateTime *string     `json:"createTime"`
}
