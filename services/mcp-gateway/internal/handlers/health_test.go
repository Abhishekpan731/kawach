package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// TestLive tests the liveness probe endpoint
func TestLive(t *testing.T) {
	router := setupTestRouter()
	handler := NewHealthHandler(nil, nil)
	router.GET("/health/live", handler.Live)

	req := httptest.NewRequest("GET", "/health/live", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"status":"ok"`)
}

// TestReady tests the readiness probe endpoint
func TestReady(t *testing.T) {
	tests := []struct {
		name          string
		setupDB       bool
		dbWillSucceed bool
		setupRedis    bool
		wantStatus    int
		wantResponse  string
	}{
		{
			name:          "database down",
			setupDB:       true,
			dbWillSucceed: false,
			setupRedis:    false,
			wantStatus:    http.StatusServiceUnavailable,
			wantResponse:  `"status":"down"`,
		},
		{
			name:          "no dependencies",
			setupDB:       false,
			dbWillSucceed: false,
			setupRedis:    false,
			wantStatus:    http.StatusServiceUnavailable,
			wantResponse:  `"status":"down"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mockDB *sql.DB
			var mock sqlmock.Sqlmock

			if tt.setupDB {
				var err error
				mockDB, mock, err = sqlmock.New(sqlmock.MonitorPingsOption(true))
				assert.NoError(t, err)
				defer mockDB.Close()

				if tt.dbWillSucceed {
					mock.ExpectPing()
				} else {
					mock.ExpectPing().WillReturnError(assert.AnError)
				}
			}

			var handler *HealthHandler
			if tt.setupDB {
				handler = NewHealthHandler(mockDB, nil)
			} else {
				handler = NewHealthHandler(nil, nil)
			}

			router := setupTestRouter()
			router.GET("/health/ready", handler.Ready)

			req := httptest.NewRequest("GET", "/health/ready", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.wantResponse)
		})
	}
}

// TestStatus tests the detailed status endpoint
func TestStatus(t *testing.T) {
	t.Run("healthy status", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
		assert.NoError(t, err)
		defer db.Close()

		mock.ExpectPing()

		handler := NewHealthHandler(db, nil)
		router := setupTestRouter()
		router.GET("/health/status", handler.Status)

		req := httptest.NewRequest("GET", "/health/status", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		// Status will be degraded/down because Redis is nil
		assert.Contains(t, w.Body.String(), `"components"`)
		assert.Contains(t, w.Body.String(), `"uptime"`)
	})

	t.Run("nil dependencies", func(t *testing.T) {
		handler := NewHealthHandler(nil, nil)
		router := setupTestRouter()
		router.GET("/health/status", handler.Status)

		req := httptest.NewRequest("GET", "/health/status", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
		assert.Contains(t, w.Body.String(), `"status":"down"`)
	})
}

// TestCheckDatabase tests database health checking
func TestCheckDatabase(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(sqlmock.Sqlmock)
		wantOk    bool
	}{
		{
			name: "database healthy",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPing()
			},
			wantOk: true,
		},
		{
			name: "database error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPing().WillReturnError(assert.AnError)
			},
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
			assert.NoError(t, err)
			defer db.Close()

			tt.setupMock(mock)

			handler := NewHealthHandler(db, nil)
			ctx := context.Background()
			result := handler.checkDatabase(ctx)

			assert.Equal(t, tt.wantOk, result)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}

	t.Run("nil database", func(t *testing.T) {
		handler := NewHealthHandler(nil, nil)
		ctx := context.Background()
		result := handler.checkDatabase(ctx)
		assert.False(t, result)
	})
}

// TestGetDatabaseStatus tests detailed database status
func TestGetDatabaseStatus(t *testing.T) {
	t.Run("database healthy", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
		assert.NoError(t, err)
		defer db.Close()

		mock.ExpectPing()

		handler := NewHealthHandler(db, nil)
		ctx := context.Background()
		status := handler.getDatabaseStatus(ctx)

		assert.Equal(t, "ok", status.Status)
		assert.NotEmpty(t, status.Latency)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
		assert.NoError(t, err)
		defer db.Close()

		mock.ExpectPing().WillReturnError(assert.AnError)

		handler := NewHealthHandler(db, nil)
		ctx := context.Background()
		status := handler.getDatabaseStatus(ctx)

		assert.Equal(t, "down", status.Status)
		assert.NotEmpty(t, status.Message)
	})

	t.Run("nil database", func(t *testing.T) {
		handler := NewHealthHandler(nil, nil)
		ctx := context.Background()
		status := handler.getDatabaseStatus(ctx)

		assert.Equal(t, "down", status.Status)
		assert.Equal(t, "database not initialized", status.Message)
	})
}

// TestNewHealthHandler tests handler creation
func TestNewHealthHandler(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	handler := NewHealthHandler(db, nil)

	assert.NotNil(t, handler)
	assert.NotNil(t, handler.db)
	assert.False(t, handler.startTime.IsZero())
	assert.True(t, time.Since(handler.startTime) < time.Second)
}
