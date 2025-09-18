package request

// CreateLinkRequest リンク作成リクエスト
type CreateLinkRequest struct {
	URL         string  `json:"url" binding:"required,url" example:"https://example.com"`
	Title       string  `json:"title" binding:"required" example:"Example Website"`
	Description *string `json:"description,omitempty" example:"This is an example website"`
	Category    *string `json:"category,omitempty" example:"technology"`
}

// UpdateLinkRequest リンク更新リクエスト
type UpdateLinkRequest struct {
	Title       string  `json:"title" binding:"required" example:"Updated Example Website"`
	Description *string `json:"description,omitempty" example:"This is an updated example website"`
	Category    *string `json:"category,omitempty" example:"technology"`
}