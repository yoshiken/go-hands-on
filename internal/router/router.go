package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yoshiken/go-hands-on/internal/handler"
)

// Setup ルーターの設定
func Setup(healthHandler *handler.HealthHandler) *gin.Engine {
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

	// 将来のAPIルートグループ
	// api := r.Group("/api")
	// {
	// 	// 認証関連ルート（将来実装）
	// 	// auth := api.Group("/auth")
	// 	// {
	// 	//     auth.POST("/signup", authHandler.SignUp)
	// 	// }
	//
	// 	// リンク関連ルート（将来実装）
	// 	// links := api.Group("/links")
	// 	// links.Use(middleware.JWTAuth()) // 認証必須
	// 	// {
	// 	//     links.GET("", linkHandler.GetLinks)
	// 	// }
	// }

	return r
}
