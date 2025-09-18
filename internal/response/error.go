package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorResponse OpenAPI仕様に準拠したエラーレスポンス
type ErrorResponse struct {
	Error   string   `json:"error"`
	Message string   `json:"message"`
	Details []string `json:"details,omitempty"`
}

// NewErrorResponse エラーレスポンスを生成
func NewErrorResponse(error, message string, details ...string) *ErrorResponse {
	return &ErrorResponse{
		Error:   error,
		Message: message,
		Details: details,
	}
}

// SendError 統一されたエラーレスポンスをクライアントに送信
func SendError(c *gin.Context, status int, error, message string, details ...string) {
	errorResponse := NewErrorResponse(error, message, details...)
	c.JSON(status, errorResponse)
}

// SendValidationError バリデーションエラーをクライアントに送信
func SendValidationError(c *gin.Context, details ...string) {
	SendError(c, http.StatusBadRequest, "バリデーションエラー", "リクエストの内容に不備があります", details...)
}

// SendInternalError 内部エラーをクライアントに送信
func SendInternalError(c *gin.Context, message string) {
	SendError(c, http.StatusInternalServerError, "内部エラー", message)
}

// SendNotFoundError リソースが見つからないエラーをクライアントに送信
func SendNotFoundError(c *gin.Context, resource string) {
	SendError(c, http.StatusNotFound, "リソースが見つかりません", resource+"が存在しません")
}

// SendUnauthorizedError 認証エラーをクライアントに送信
func SendUnauthorizedError(c *gin.Context) {
	SendError(c, http.StatusUnauthorized, "未認証", "認証が必要です")
}

// SendForbiddenError 権限エラーをクライアントに送信
func SendForbiddenError(c *gin.Context, message string) {
	SendError(c, http.StatusForbidden, "権限不足", message)
}