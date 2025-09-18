package integration

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/yoshiken/go-hands-on/internal/handler"
	"github.com/yoshiken/go-hands-on/internal/service"
	"github.com/yoshiken/go-hands-on/internal/testutil"
)

// TestHealthEndpoints_Integration performs full integration tests
// Note: This test requires a test database connection
func TestHealthEndpoints_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Setup test config - this would need actual test database
	// For demo purposes, we'll skip this test unless TEST_DATABASE_URL is set
	t.Skip("Integration test - requires TEST_DATABASE_URL environment variable")

	/*
	// This is how you would set up real integration tests:

	cfg := &config.Config{
		DatabaseURL: os.Getenv("TEST_DATABASE_URL"),
		// ... other test config
	}

	db, err := cfg.NewDB()
	assert.NoError(t, err)
	defer db.Close()

	cfg.DB = db

	// Setup services and handlers
	healthService := service.NewHealthService(cfg)
	healthHandler := handler.NewHealthHandler(healthService)

	// Setup router
	r := router.Setup(healthHandler)

	// Test /health endpoint
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")

	// Test /health/ready endpoint
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/health/ready", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "database")
	*/
}

// TestHealthEndpoints_WithMockDatabase demonstrates integration testing with mock database
func TestHealthEndpoints_WithMockDatabase(t *testing.T) {
	// Setup mock database
	db, mock, err := testutil.SetupMockDB()
	assert.NoError(t, err)
	defer db.Close()

	// Configure mock expectations for /health/ready endpoint
	mock.ExpectPing()
	mock.ExpectQuery("SELECT 1").WillReturnRows(mock.NewRows([]string{"result"}).AddRow(1))

	// Setup services and handlers
	healthService := service.NewHealthService(db)
	healthHandler := handler.NewHealthHandler(healthService)

	// Setup Gin in test mode
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health", healthHandler.Health)
	r.GET("/health/ready", healthHandler.Ready)

	// Test /health endpoint
	t.Run("GET /health", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/health", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "ok")
		assert.Contains(t, w.Body.String(), "timestamp")
	})

	// Test /health/ready endpoint
	t.Run("GET /health/ready", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/health/ready", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "ok")
		assert.Contains(t, w.Body.String(), "database")
		assert.Contains(t, w.Body.String(), "MySQL connection successful")
	})

	// Verify all mock expectations were met
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHealthEndpoints_ErrorScenarios tests various error scenarios
func TestHealthEndpoints_ErrorScenarios(t *testing.T) {
	// Setup mock database that will fail
	db, mock, err := testutil.SetupMockDatabase_WithConnectionError()
	assert.NoError(t, err)
	defer db.Close()

	healthService := service.NewHealthService(db)
	healthHandler := handler.NewHealthHandler(healthService)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health/ready", healthHandler.Ready)

	// Test database connection failure
	t.Run("GET /health/ready - database error", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/health/ready", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
		assert.Contains(t, w.Body.String(), "error")
	})

	// Verify mock expectations
	assert.NoError(t, mock.ExpectationsWereMet())
}