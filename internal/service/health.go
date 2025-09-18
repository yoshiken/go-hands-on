package service

import (
	"database/sql"
	"time"

	"github.com/yoshiken/go-hands-on/internal/response"
)

// HealthService ヘルスチェックサービス
type HealthService struct {
	db        *sql.DB
	startTime time.Time
}

// NewHealthService ヘルスチェックサービスを作成
func NewHealthService(db *sql.DB) *HealthService {
	return &HealthService{
		db:        db,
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

	if s.db == nil {
		return response.NewDatabaseCheck("error", "Database connection not initialized", 0)
	}

	// データベースへのPingを実行
	err := s.db.Ping()
	responseTime := time.Since(start)

	if err != nil {
		return response.NewDatabaseCheck("error", "Database connection failed: "+err.Error(), responseTime)
	}

	// 簡単なクエリを実行してより詳細な確認
	var result int
	err = s.db.QueryRow("SELECT 1").Scan(&result)
	responseTime = time.Since(start)

	if err != nil {
		return response.NewDatabaseCheck("error", "Database query failed: "+err.Error(), responseTime)
	}

	return response.NewDatabaseCheck("ok", "MySQL connection successful", responseTime)
}

// GetUptime アプリケーションの稼働時間を取得
func (s *HealthService) GetUptime() time.Duration {
	return time.Since(s.startTime)
}