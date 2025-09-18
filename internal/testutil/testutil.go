package testutil

import (
	"database/sql"
	"database/sql/driver"
	"net/http/httptest"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// SetupTestGin creates a Gin engine in test mode
func SetupTestGin() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// SetupMockDB creates a mock database connection
func SetupMockDB() (*sql.DB, sqlmock.Sqlmock, error) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		return nil, nil, err
	}
	return db, mock, nil
}

// AnyTime matches any time.Time value in SQL mock expectations
type AnyTime struct{}

func (a AnyTime) Match(v driver.Value) bool {
	_, ok := v.(time.Time)
	return ok
}


// AssertJSONResponse checks if the response matches expected JSON
func AssertJSONResponse(t assert.TestingT, w *httptest.ResponseRecorder, expectedStatus int, expectedBody string) {
	assert.Equal(t, expectedStatus, w.Code)
	assert.JSONEq(t, expectedBody, w.Body.String())
}

// SetupMockDatabase_WithConnectionError creates a mock database that will fail on ping
func SetupMockDatabase_WithConnectionError() (*sql.DB, sqlmock.Sqlmock, error) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		return nil, nil, err
	}

	// Pre-configure to fail on ping
	mock.ExpectPing().WillReturnError(sql.ErrConnDone)

	return db, mock, nil
}