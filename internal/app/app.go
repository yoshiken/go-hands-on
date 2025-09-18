package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/samber/do/v2"
	"github.com/yoshiken/go-hands-on/internal/config"
	"github.com/yoshiken/go-hands-on/internal/container"
	"github.com/yoshiken/go-hands-on/internal/handler"
	"github.com/yoshiken/go-hands-on/internal/router"
)

// App アプリケーションのメイン構造体
type App struct {
	container *do.RootScope
	server    *http.Server
}

// New 新しいアプリケーションインスタンスを作成
func New() *App {
	return &App{}
}

// Initialize アプリケーションを初期化
func (a *App) Initialize() error {
	// DI コンテナを設定
	a.container = container.SetupContainer()

	// Config を取得して Gin のモードを設定
	cfg, err := do.Invoke[*config.Config](a.container)
	if err != nil {
		return fmt.Errorf("failed to get config: %w", err)
	}
	gin.SetMode(cfg.GinMode)

	// HealthHandler を取得
	healthHandler, err := do.Invoke[*handler.HealthHandler](a.container)
	if err != nil {
		return fmt.Errorf("failed to get health handler: %w", err)
	}

	// AuthHandler を取得
	authHandler, err := do.Invoke[*handler.AuthHandler](a.container)
	if err != nil {
		return fmt.Errorf("failed to get auth handler: %w", err)
	}

	// LinkHandler を取得
	linkHandler, err := do.Invoke[*handler.LinkHandler](a.container)
	if err != nil {
		return fmt.Errorf("failed to get link handler: %w", err)
	}

	// ルーター設定
	r := router.Setup(healthHandler, authHandler, linkHandler)

	// HTTP サーバーを設定
	a.server = &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
		// 本番環境向けの設定
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return nil
}

// Run アプリケーションを実行
func (a *App) Run() error {
	// Config を取得してポート情報をログに出力
	cfg, err := do.Invoke[*config.Config](a.container)
	if err != nil {
		return fmt.Errorf("failed to get config: %w", err)
	}

	// Graceful shutdown の設定
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// サーバーを別のゴルーチンで開始
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// シグナル待機
	<-ctx.Done()

	log.Println("Shutdown signal received")

	// Graceful shutdown
	return a.Shutdown()
}

// Shutdown アプリケーションを正常にシャットダウン
func (a *App) Shutdown() error {
	log.Println("Shutting down server...")

	// サーバーの graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	// DI コンテナのクリーンアップ（samber/do の場合）
	if a.container != nil {
		a.container.Shutdown()
	}

	log.Println("Server shutdown completed")
	return nil
}