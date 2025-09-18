package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yoshiken/go-hands-on/ent/enttest"
	"github.com/yoshiken/go-hands-on/internal/repository"
	"github.com/yoshiken/go-hands-on/internal/request"
	"github.com/yoshiken/go-hands-on/internal/response"
	"github.com/yoshiken/go-hands-on/internal/service"
	_ "github.com/mattn/go-sqlite3"
)

// テスト用のGinエンジンをセットアップ
func setupGinTest() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestAuthHandler_Register_should_create_user_and_return_201(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.POST("/auth/register", handler.Register)

	requestBody := request.RegisterRequest{
		Email:    "test@example.com",
		Password: "password123",
		Name:     "Test User",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	// Act
	req := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusCreated, w.Code, "ステータスコードが201でない")

	var response response.UserResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err, "レスポンスのJSONパースに失敗")

	assert.NotZero(t, response.ID, "ユーザーIDが設定されていない")
	assert.Equal(t, requestBody.Email, response.Email, "メールアドレスが一致しない")
	assert.Equal(t, requestBody.Name, response.Name, "名前が一致しない")
	assert.NotZero(t, response.CreatedAt, "作成日時が設定されていない")
}

func TestAuthHandler_Register_should_return_400_when_email_is_missing(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.POST("/auth/register", handler.Register)

	requestBody := request.RegisterRequest{
		Email:    "", // 空のメール
		Password: "password123",
		Name:     "Test User",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	// Act
	req := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code, "バリデーションエラーで400が返されていない")

	var errorResponse response.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
	require.NoError(t, err)
	assert.Contains(t, errorResponse.Error, "Email is required", "適切なエラーメッセージが含まれていない")
}

func TestAuthHandler_Register_should_return_409_when_email_already_exists(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.POST("/auth/register", handler.Register)

	email := "duplicate@example.com"

	// 既存ユーザーを作成
	_, err := userService.Create(context.Background(), email, "password1", "User1")
	require.NoError(t, err)

	requestBody := request.RegisterRequest{
		Email:    email,
		Password: "password2",
		Name:     "User2",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	// Act
	req := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusConflict, w.Code, "重複エラーで409が返されていない")

	var errorResponse response.ErrorResponse
	err = json.Unmarshal(w.Body.Bytes(), &errorResponse)
	require.NoError(t, err)
	assert.Contains(t, errorResponse.Error, "Email already exists", "重複エラーメッセージが含まれていない")
}

func TestAuthHandler_Register_should_return_400_when_request_format_is_invalid(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.POST("/auth/register", handler.Register)

	invalidJSON := `{"email": "test@example.com", "password":` // 不正なJSON

	// Act
	req := httptest.NewRequest("POST", "/auth/register", bytes.NewBufferString(invalidJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code, "不正なJSONで400が返されていない")

	var errorResponse response.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
	require.NoError(t, err)
	assert.Contains(t, errorResponse.Error, "Invalid request format", "フォーマットエラーメッセージが含まれていない")
}

func TestAuthHandler_Login_should_return_token_and_user_when_credentials_are_valid(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.POST("/auth/login", handler.Login)

	email := "login@example.com"
	password := "correctpassword"
	name := "Login User"

	// 事前にユーザーを作成
	createdUser, err := userService.Create(context.Background(), email, password, name)
	require.NoError(t, err)

	requestBody := request.LoginRequest{
		Email:    email,
		Password: password,
	}
	bodyBytes, _ := json.Marshal(requestBody)

	// Act
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code, "正しい認証情報で200が返されていない")

	var response response.AuthResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.NotEmpty(t, response.Token, "トークンが空")
	assert.NotNil(t, response.User, "ユーザー情報がnil")
	assert.Equal(t, createdUser.ID, response.User.ID, "ユーザーIDが一致しない")
	assert.Equal(t, email, response.User.Email, "メールアドレスが一致しない")
	assert.Equal(t, name, response.User.Name, "名前が一致しない")
}

func TestAuthHandler_Login_should_return_401_when_password_is_wrong(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.POST("/auth/login", handler.Login)

	email := "wrongpass@example.com"
	correctPassword := "correctpassword"
	wrongPassword := "wrongpassword"

	// 事前にユーザーを作成
	_, err := userService.Create(context.Background(), email, correctPassword, "User")
	require.NoError(t, err)

	requestBody := request.LoginRequest{
		Email:    email,
		Password: wrongPassword,
	}
	bodyBytes, _ := json.Marshal(requestBody)

	// Act
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, w.Code, "間違ったパスワードで401が返されていない")

	var errorResponse response.ErrorResponse
	err = json.Unmarshal(w.Body.Bytes(), &errorResponse)
	require.NoError(t, err)
	assert.Contains(t, errorResponse.Error, "Invalid email or password", "認証エラーメッセージが含まれていない")
}

func TestAuthHandler_Login_should_return_401_when_user_does_not_exist(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.POST("/auth/login", handler.Login)

	requestBody := request.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "anypassword",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	// Act
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, w.Code, "存在しないユーザーで401が返されていない")

	var errorResponse response.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
	require.NoError(t, err)
	assert.Contains(t, errorResponse.Error, "Invalid email or password", "認証エラーメッセージが含まれていない")
}

func TestAuthHandler_GetProfile_should_return_user_profile_when_authenticated(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.GET("/auth/profile", handler.GetProfile)

	email := "profile@example.com"
	name := "Profile User"

	// 事前にユーザーを作成
	createdUser, err := userService.Create(context.Background(), email, "password", name)
	require.NoError(t, err)

	// Act
	req := httptest.NewRequest("GET", "/auth/profile", nil)
	req.Header.Set("X-User-ID", fmt.Sprintf("%d", createdUser.ID)) // 暫定的な認証方法
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code, "認証されたユーザーで200が返されていない")

	var response response.UserResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, createdUser.ID, response.ID, "ユーザーIDが一致しない")
	assert.Equal(t, email, response.Email, "メールアドレスが一致しない")
	assert.Equal(t, name, response.Name, "名前が一致しない")
}

func TestAuthHandler_GetProfile_should_return_401_when_not_authenticated(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.GET("/auth/profile", handler.GetProfile)

	// Act
	req := httptest.NewRequest("GET", "/auth/profile", nil)
	// X-User-IDヘッダーを設定しない（未認証状態をシミュレート）
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, w.Code, "未認証で401が返されていない")

	var errorResponse response.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
	require.NoError(t, err)
	assert.Contains(t, errorResponse.Error, "Authentication required", "認証が必要のメッセージが含まれていない")
}

func TestAuthHandler_UpdateProfile_should_update_user_name(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	userService := service.NewUserService(repo)
	handler := NewAuthHandler(userService)

	router := setupGinTest()
	router.PUT("/auth/profile", handler.UpdateProfile)

	email := "updateprofile@example.com"
	originalName := "Original Name"
	updatedName := "Updated Name"

	// 事前にユーザーを作成
	createdUser, err := userService.Create(context.Background(), email, "password", originalName)
	require.NoError(t, err)

	requestBody := request.UpdateProfileRequest{
		Name: updatedName,
	}
	bodyBytes, _ := json.Marshal(requestBody)

	// Act
	req := httptest.NewRequest("PUT", "/auth/profile", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", fmt.Sprintf("%d", createdUser.ID))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code, "プロフィール更新で200が返されていない")

	var response response.SuccessResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response.Message, "Profile updated successfully", "成功メッセージが含まれていない")

	// 実際に更新されているかを確認
	updatedUser, err := userService.GetByID(context.Background(), createdUser.ID)
	require.NoError(t, err)
	assert.Equal(t, updatedName, updatedUser.Edges.Info.Name, "名前が更新されていない")
}