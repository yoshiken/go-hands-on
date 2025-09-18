package response

import (
	"time"

	"github.com/yoshiken/go-hands-on/ent"
)

// UserResponse ユーザーレスポンス
type UserResponse struct {
	ID        int       `json:"id" example:"1"`
	Name      string    `json:"name" example:"John Doe"`
	Email     string    `json:"email" example:"user@example.com"`
	CreatedAt time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// NewUserResponse ユーザーレスポンスを生成
func NewUserResponse(user *ent.User) *UserResponse {
	response := &UserResponse{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	// user_infoが取得されている場合
	if user.Edges.Info != nil {
		response.Name = user.Edges.Info.Name
		response.Email = user.Edges.Info.Email
	}

	return response
}

// AuthResponse 認証レスポンス
type AuthResponse struct {
	Token string        `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User  *UserResponse `json:"user"`
}

// NewAuthResponse 認証レスポンスを生成
func NewAuthResponse(token string, user *ent.User) *AuthResponse {
	return &AuthResponse{
		Token: token,
		User:  NewUserResponse(user),
	}
}

// SuccessResponse 成功レスポンス
type SuccessResponse struct {
	Message string `json:"message" example:"Operation completed successfully"`
}

// NewSuccessResponse 成功レスポンスを生成
func NewSuccessResponse(message string) *SuccessResponse {
	return &SuccessResponse{
		Message: message,
	}
}