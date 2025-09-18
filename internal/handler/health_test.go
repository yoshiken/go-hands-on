package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yoshiken/go-hands-on/internal/service"
	"github.com/yoshiken/go-hands-on/internal/testutil"
)

func TestHealthHandler_Health(t *testing.T) {
	// Setup - create actual service with no database (fine for basic health)
	healthService := service.NewHealthService(nil)
	handler := NewHealthHandler(healthService)

	// Setup Gin
	router := testutil.SetupTestGin()
	router.GET("/health", handler.Health)

	// Test
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"status":"ok"`)
	assert.Contains(t, w.Body.String(), `"timestamp"`)
}

func TestHealthHandler_Ready_WithDatabase(t *testing.T) {
	// Setup mock database
	db, mock, err := testutil.SetupMockDB()
	assert.NoError(t, err)
	defer db.Close()

	// Expect ping and query for successful case
	mock.ExpectPing()
	mock.ExpectQuery("SELECT 1").WillReturnRows(mock.NewRows([]string{"result"}).AddRow(1))

	// Setup service and handler
	healthService := service.NewHealthService(db)
	handler := NewHealthHandler(healthService)

	// Setup Gin
	router := testutil.SetupTestGin()
	router.GET("/health/ready", handler.Ready)

	// Test
	req, _ := http.NewRequest("GET", "/health/ready", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"status":"ok"`)
	assert.Contains(t, w.Body.String(), `"database"`)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestHealthHandler_Ready_DatabaseError(t *testing.T) {
	// Setup mock database that fails
	db, mock, err := testutil.SetupMockDatabase_WithConnectionError()
	assert.NoError(t, err)
	defer db.Close()

	// Setup service and handler
	healthService := service.NewHealthService(db)
	handler := NewHealthHandler(healthService)

	// Setup Gin
	router := testutil.SetupTestGin()
	router.GET("/health/ready", handler.Ready)

	// Test
	req, _ := http.NewRequest("GET", "/health/ready", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), `"status":"error"`)
	assert.NoError(t, mock.ExpectationsWereMet())
}

