package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yoshiken/go-hands-on/internal/service"
)

// HealthHandler ヘルスチェックハンドラー
type HealthHandler struct {
	healthService *service.HealthService
}

// NewHealthHandler ヘルスチェックハンドラーを作成
func NewHealthHandler(healthService *service.HealthService) *HealthHandler {
	return &HealthHandler{
		healthService: healthService,
	}
}

// Health 基本的なヘルスチェック
// @Summary 基本ヘルスチェック
// @Description アプリケーションの基本的な生存確認
// @Tags Health
// @Produce json
// @Success 200 {object} response.BasicHealthResponse
// @Failure 503 {object} response.ErrorResponse
// @Router /health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	response := h.healthService.BasicHealth()
	c.JSON(http.StatusOK, response)
}

// Ready Readinessヘルスチェック
// @Summary Readinessチェック
// @Description アプリケーションの準備状態確認（データベース接続含む）
// @Tags Health
// @Produce json
// @Success 200 {object} response.ReadinessHealthResponse
// @Failure 503 {object} response.ReadinessHealthResponse
// @Router /health/ready [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	response := h.healthService.ReadinessHealth()

	// データベース接続に問題がある場合は503を返す
	if response.Status == "error" {
		c.JSON(http.StatusServiceUnavailable, response)
		return
	}

	c.JSON(http.StatusOK, response)
}