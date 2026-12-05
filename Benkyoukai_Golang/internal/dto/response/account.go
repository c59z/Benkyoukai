package response

type GetUserInfo struct {
	ID         int64   `json:"id"`
	Username   string  `json:"username"`
	Nickname   *string `json:"nickname"`
	Email      *string `json:"email"`
	Sex        *string `json:"sex"`
	Avatar     *string `json:"avatar"`
	CreateDate *string `json:"createDate"`
	UpdateDate *string `json:"updateDate"`
}
