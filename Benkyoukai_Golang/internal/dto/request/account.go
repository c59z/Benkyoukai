package request

type ChangePassword struct {
	PasswordOld string `json:"passwordOld"`
	Password    string `json:"password"`
	Confirm     string `json:"confirm"`
}

type UpdateUserInfo struct {
	Nickname *string `json:"nickname"`
	Email    *string `json:"email"`
	Sex      *string `json:"sex"`
}
