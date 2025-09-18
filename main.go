package main

import (
	"log"

	"github.com/yoshiken/go-hands-on/internal/app"
)

func main() {
	// アプリケーション初期化
	application := app.New()

	if err := application.Initialize(); err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	// アプリケーション実行（graceful shutdown 対応）
	if err := application.Run(); err != nil {
		log.Fatalf("Failed to run application: %v", err)
	}
}