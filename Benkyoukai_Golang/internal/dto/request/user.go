package request

import "unicode/utf8"

type Register struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Confirm  string `json:"confirm"`
}

type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (r Register) ValidationMessage() string {
	switch {
	case r.Username == "":
		return "请输入用户名"
	case utf8.RuneCountInString(r.Username) > 20:
		return "用户名不能超过20个字符"
	case r.Password == "":
		return "请输入密码"
	case r.Confirm == "":
		return "请输入确认密码"
	case r.Password != r.Confirm:
		return "两次密码不一致"
	}

	switch length := utf8.RuneCountInString(r.Password); {
	case length < 6:
		return "密码的长度不能小于6"
	case length > 16:
		return "密码不能超过16个字符"
	default:
		return ""
	}
}

func (r Login) ValidationMessage() string {
	switch {
	case r.Username == "":
		return "请输入用户名"
	case utf8.RuneCountInString(r.Username) > 20:
		return "用户名不能超过20个字符"
	case r.Password == "":
		return "请输入密码"
	}
	return ""
}
