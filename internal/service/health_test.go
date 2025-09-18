package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/yoshiken/go-hands-on/ent/enttest"
	_ "github.com/mattn/go-sqlite3"
)

func TestHealthService_BasicHealth_should_return_ok_status(t *testing.T) {
	// Arrange
	service := NewHealthService(nil) // Ent clientがnilでもBasicHealthは動作する

	// Act
	result := service.BasicHealth()

	// Assert
	assert.Equal(t, "ok", result.Status)
	assert.WithinDuration(t, time.Now(), result.Timestamp, 1*time.Second)
}

func TestHealthService_ReadinessHealth_should_return_ok_when_database_is_accessible(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	service := NewHealthService(client)

	// Act
	result := service.ReadinessHealth()

	// Assert
	assert.Equal(t, "ok", result.Status)
	assert.WithinDuration(t, time.Now(), result.Timestamp, 1*time.Second)
	assert.NotEmpty(t, result.Uptime)
	assert.Equal(t, "ok", result.Checks.Database.Status)
	assert.Equal(t, "MySQL connection successful", result.Checks.Database.Message)
	assert.Greater(t, result.Checks.Database.ResponseTime, time.Duration(0))
}

func TestHealthService_ReadinessHealth_should_return_error_when_client_is_nil(t *testing.T) {
	// Arrange
	service := NewHealthService(nil)

	// Act
	result := service.ReadinessHealth()

	// Assert
	assert.Equal(t, "error", result.Status)
	assert.WithinDuration(t, time.Now(), result.Timestamp, 1*time.Second)
	assert.NotEmpty(t, result.Uptime)
	assert.Equal(t, "error", result.Checks.Database.Status)
	assert.Equal(t, "Database connection not initialized", result.Checks.Database.Message)
	assert.Equal(t, time.Duration(0), result.Checks.Database.ResponseTime)
}

func TestHealthService_GetUptime_should_return_positive_duration(t *testing.T) {
	// Arrange
	service := NewHealthService(nil)

	// 少し待って uptime が測定可能になるようにする
	time.Sleep(1 * time.Millisecond)

	// Act
	uptime := service.GetUptime()

	// Assert
	assert.Greater(t, uptime, time.Duration(0), "Uptimeは正の値であるべき")
	assert.Less(t, uptime, 1*time.Second, "このテストでのUptimeは1秒未満であるべき")
}