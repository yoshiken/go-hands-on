package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yoshiken/go-hands-on/internal/handler"
)

// Setup ルーターの設定
func Setup(healthHandler *handler.HealthHandler, authHandler *handler.AuthHandler, linkHandler *handler.LinkHandler) *gin.Engine {
	r := gin.Default()

	// ヘルスチェックエンドポイント
	r.GET("/health", healthHandler.Health)
	r.GET("/health/ready", healthHandler.Ready)

	// Hello World エンドポイント（デモ用）
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello World!",
		})
	})

	// APIルートグループ
	api := r.Group("/api")
	{
		// 認証関連ルート
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/profile", authHandler.GetProfile)
			auth.PUT("/profile", authHandler.UpdateProfile)
			auth.PUT("/password", authHandler.UpdatePassword)
		}

		// リンク関連ルート
		links := api.Group("/links")
		{
			// パブリックルート
			links.GET("", linkHandler.List)
			links.GET("/:id", linkHandler.GetByID)

			// 認証が必要なルート (TODO: JWT認証ミドルウェア実装後に有効化)
			links.POST("", linkHandler.Create)
			links.GET("/my", linkHandler.GetMyLinks)
			links.PUT("/:id", linkHandler.Update)
			links.DELETE("/:id", linkHandler.Delete)
		}
	}

	return r
}
