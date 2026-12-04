package response

type Register struct {
	ID       int64
	Username string `json:"username"`
}
