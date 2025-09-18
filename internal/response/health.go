package response

import "time"

// BasicHealthResponse 基本ヘルスチェックレスポンス
type BasicHealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

// ReadinessHealthResponse Readinessヘルスチェックレスポンス
type ReadinessHealthResponse struct {
	Status    string              `json:"status"`
	Timestamp time.Time           `json:"timestamp"`
	Checks    HealthChecks        `json:"checks"`
	Uptime    string              `json:"uptime"`
}

// HealthChecks 各種ヘルスチェック結果
type HealthChecks struct {
	Database DatabaseCheck `json:"database"`
}

// DatabaseCheck データベース接続チェック結果
type DatabaseCheck struct {
	Status       string        `json:"status"`
	ResponseTime time.Duration `json:"response_time"`
	Message      string        `json:"message"`
}

// NewBasicHealthResponse 基本ヘルスチェックレスポンスを生成
func NewBasicHealthResponse() *BasicHealthResponse {
	return &BasicHealthResponse{
		Status:    "ok",
		Timestamp: time.Now(),
	}
}

// NewReadinessHealthResponse Readinessヘルスチェックレスポンスを生成
func NewReadinessHealthResponse(dbCheck DatabaseCheck, uptime time.Duration) *ReadinessHealthResponse {
	status := "ok"
	if dbCheck.Status != "ok" {
		status = "error"
	}

	return &ReadinessHealthResponse{
		Status:    status,
		Timestamp: time.Now(),
		Checks: HealthChecks{
			Database: dbCheck,
		},
		Uptime: uptime.String(),
	}
}

// NewDatabaseCheck データベースチェック結果を生成
func NewDatabaseCheck(status, message string, responseTime time.Duration) DatabaseCheck {
	return DatabaseCheck{
		Status:       status,
		ResponseTime: responseTime,
		Message:      message,
	}
}