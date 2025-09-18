package service

import (
	"context"
	"time"

	"github.com/yoshiken/go-hands-on/ent"
	"github.com/yoshiken/go-hands-on/internal/response"
)

// HealthService ヘルスチェックサービス
type HealthService struct {
	client    *ent.Client
	startTime time.Time
}

// NewHealthService ヘルスチェックサービスを作成
func NewHealthService(client *ent.Client) *HealthService {
	return &HealthService{
		client:    client,
		startTime: time.Now(),
	}
}

// BasicHealth 基本的なヘルスチェック
func (s *HealthService) BasicHealth() *response.BasicHealthResponse {
	return response.NewBasicHealthResponse()
}

// ReadinessHealth Readinessヘルスチェック（データベース接続含む）
func (s *HealthService) ReadinessHealth() *response.ReadinessHealthResponse {
	dbCheck := s.checkDatabase()
	uptime := time.Since(s.startTime)

	return response.NewReadinessHealthResponse(dbCheck, uptime)
}

// checkDatabase データベース接続チェック
func (s *HealthService) checkDatabase() response.DatabaseCheck {
	start := time.Now()

	if s.client == nil {
		return response.NewDatabaseCheck("error", "Database connection not initialized", 0)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// データベースへの接続確認
	_, err := s.client.User.Query().Count(ctx)
	responseTime := time.Since(start)

	if err != nil {
		return response.NewDatabaseCheck("error", "Database connection failed: "+err.Error(), responseTime)
	}

	return response.NewDatabaseCheck("ok", "MySQL connection successful", responseTime)
}

// GetUptime アプリケーションの稼働時間を取得
func (s *HealthService) GetUptime() time.Duration {
	return time.Since(s.startTime)
}