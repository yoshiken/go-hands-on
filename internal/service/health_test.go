package service

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/yoshiken/go-hands-on/internal/testutil"
)

func TestHealthService_BasicHealth(t *testing.T) {
	// Setup
	service := NewHealthService(nil) // nil DB is fine for basic health

	// Test
	result := service.BasicHealth()

	// Assertions
	assert.Equal(t, "ok", result.Status)
	assert.WithinDuration(t, time.Now(), result.Timestamp, 1*time.Second)
}

func TestHealthService_ReadinessHealth_Success(t *testing.T) {
	// Setup mock database
	db, mock, err := testutil.SetupMockDB()
	assert.NoError(t, err)
	defer db.Close()

	// Expect ping and query
	mock.ExpectPing()
	mock.ExpectQuery("SELECT 1").WillReturnRows(sqlmock.NewRows([]string{"result"}).AddRow(1))

	// Create service
	service := NewHealthService(db)

	// Test
	result := service.ReadinessHealth()

	// Assertions
	assert.Equal(t, "ok", result.Status)
	assert.WithinDuration(t, time.Now(), result.Timestamp, 1*time.Second)
	assert.NotEmpty(t, result.Uptime)
	assert.Equal(t, "ok", result.Checks.Database.Status)
	assert.Equal(t, "MySQL connection successful", result.Checks.Database.Message)
	assert.Greater(t, result.Checks.Database.ResponseTime, time.Duration(0))

	// Verify all expectations were met
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestHealthService_ReadinessHealth_DatabaseError(t *testing.T) {
	// Setup mock database that fails on ping
	db, mock, err := testutil.SetupMockDatabase_WithConnectionError()
	assert.NoError(t, err)
	defer db.Close()

	// Create service
	service := NewHealthService(db)

	// Test
	result := service.ReadinessHealth()

	// Assertions
	assert.Equal(t, "error", result.Status)
	assert.WithinDuration(t, time.Now(), result.Timestamp, 1*time.Second)
	assert.NotEmpty(t, result.Uptime)
	assert.Equal(t, "error", result.Checks.Database.Status)
	assert.Contains(t, result.Checks.Database.Message, "Database connection failed")

	// Verify all expectations were met
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestHealthService_GetUptime(t *testing.T) {
	// Setup
	service := NewHealthService(nil)

	// Wait a tiny bit to ensure uptime is measurable
	time.Sleep(1 * time.Millisecond)

	// Test
	uptime := service.GetUptime()

	// Assertions
	assert.Greater(t, uptime, time.Duration(0))
	assert.Less(t, uptime, 1*time.Second) // Should be very small for this test
}

func TestHealthService_checkDatabase_NilDB(t *testing.T) {
	// Setup
	service := NewHealthService(nil)

	// Test
	result := service.checkDatabase()

	// Assertions
	assert.Equal(t, "error", result.Status)
	assert.Equal(t, "Database connection not initialized", result.Message)
	assert.Equal(t, time.Duration(0), result.ResponseTime)
}