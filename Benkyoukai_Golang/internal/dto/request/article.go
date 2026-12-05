package request

import (
	"encoding/json"
	"strconv"
)

// ID accepts either a JSON integer or its decimal string representation.
type ID int64

func (id *ID) UnmarshalJSON(data []byte) error {
	var value json.Number
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value == "" {
		*id = 0
		return nil
	}
	n, err := strconv.ParseInt(string(value), 10, 64)
	*id = ID(n)
	return err
}

type PostedArticle struct {
	ID           ID      `json:"id"`
	Title        *string `json:"title"`
	Content      *string `json:"content"`
	Summary      *string `json:"summary"`
	CategoryTags *string `json:"categoryTags"`
	Thumbnail    *string `json:"thumbnail"`
}

func (r PostedArticle) Valid() bool {
	return r.Title != nil && r.Content != nil && r.CategoryTags != nil
}

type Comment struct {
	ArticleID ID      `json:"articleId"`
	ParentID  *ID     `json:"parentId"`
	Content   *string `json:"content"`
}

type KaiwaPath struct {
	Path string `json:"path"`
}
