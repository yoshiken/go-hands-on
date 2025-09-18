package response

import (
	"time"

	"github.com/yoshiken/go-hands-on/ent"
)

// LinkResponse リンクレスポンス
type LinkResponse struct {
	ID          int                  `json:"id" example:"1"`
	URL         string               `json:"url" example:"https://example.com"`
	Title       string               `json:"title" example:"Example Website"`
	Description *string              `json:"description,omitempty" example:"This is an example website"`
	Category    *string              `json:"category,omitempty" example:"technology"`
	User        *UserResponse        `json:"user,omitempty"`
	Tags        []*TagResponse       `json:"tags,omitempty"`
	CreatedAt   time.Time            `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt   time.Time            `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// NewLinkResponse リンクレスポンスを生成
func NewLinkResponse(link *ent.Link) *LinkResponse {
	response := &LinkResponse{
		ID:          link.ID,
		URL:         link.URL,
		Title:       link.Title,
		Description: link.Description,
		Category:    link.Category,
		CreatedAt:   link.CreatedAt,
		UpdatedAt:   link.UpdatedAt,
	}

	// ユーザー情報が取得されている場合
	if link.Edges.User != nil {
		response.User = NewUserResponse(link.Edges.User)
	}

	// タグ情報が取得されている場合
	if link.Edges.LinkTags != nil {
		response.Tags = make([]*TagResponse, len(link.Edges.LinkTags))
		for i, linkTag := range link.Edges.LinkTags {
			if linkTag.Edges.Tag != nil {
				response.Tags[i] = NewTagResponse(linkTag.Edges.Tag)
			}
		}
	}

	return response
}

// LinkListResponse リンク一覧レスポンス
type LinkListResponse struct {
	Links []*LinkResponse `json:"links"`
	Count int             `json:"count" example:"10"`
}

// NewLinkListResponse リンク一覧レスポンスを生成
func NewLinkListResponse(links []*ent.Link) *LinkListResponse {
	response := &LinkListResponse{
		Links: make([]*LinkResponse, len(links)),
		Count: len(links),
	}

	for i, link := range links {
		response.Links[i] = NewLinkResponse(link)
	}

	return response
}

// TagResponse タグレスポンス
type TagResponse struct {
	ID        int       `json:"id" example:"1"`
	Name      string    `json:"name" example:"technology"`
	CreatedAt time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
}

// NewTagResponse タグレスポンスを生成
func NewTagResponse(tag *ent.Tag) *TagResponse {
	return &TagResponse{
		ID:        tag.ID,
		Name:      tag.Name,
		CreatedAt: tag.CreatedAt,
	}
}