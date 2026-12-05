package response

type KaiwaVO struct {
	ID               int32   `json:"id"`
	Title            string  `json:"title"`
	Description      *string `json:"description"`
	Cover            *string `json:"cover"`
	IsFile           int32   `json:"isFile"`
	ParentID         int32   `json:"parentId"`
	AudioRootDirPath *string `json:"audioRootDirPath"`
}
