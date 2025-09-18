package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yoshiken/go-hands-on/internal/request"
	"github.com/yoshiken/go-hands-on/internal/response"
	"github.com/yoshiken/go-hands-on/internal/service"
)

// AuthHandler 認証ハンドラー
type AuthHandler struct {
	userService *service.UserService
}

// NewAuthHandler 認証ハンドラーを作成
func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
	}
}

// Register ユーザー登録
// @Summary ユーザー登録
// @Description ユーザーを新規登録します
// @Tags auth
// @Accept json
// @Produce json
// @Param body body request.RegisterRequest true "Registration Request"
// @Success 201 {object} response.UserResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request format", err.Error()))
		return
	}

	// バリデーション
	if req.Email == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Email is required", ""))
		return
	}
	if req.Password == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Password is required", ""))
		return
	}
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Name is required", ""))
		return
	}

	// ユーザーの存在確認
	exists, err := h.userService.Exists(c.Request.Context(), req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to check user existence", ""))
		return
	}
	if exists {
		c.JSON(http.StatusConflict, response.NewErrorResponse("Email already exists", ""))
		return
	}

	// ユーザー作成
	user, err := h.userService.Create(c.Request.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to create user", ""))
		return
	}

	c.JSON(http.StatusCreated, response.NewUserResponse(user))
}

// Login ユーザーログイン
// @Summary ユーザーログイン
// @Description ユーザー認証を行います
// @Tags auth
// @Accept json
// @Produce json
// @Param body body request.LoginRequest true "Login Request"
// @Success 200 {object} response.AuthResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request format", err.Error()))
		return
	}

	// バリデーション
	if req.Email == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Email is required", ""))
		return
	}
	if req.Password == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Password is required", ""))
		return
	}

	// 認証
	user, err := h.userService.Authenticate(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Invalid email or password", ""))
		return
	}

	// TODO: JWT トークン生成を実装
	token := "dummy_token"

	c.JSON(http.StatusOK, response.NewAuthResponse(token, user))
}

// GetProfile プロフィール取得
// @Summary プロフィール取得
// @Description 認証されたユーザーのプロフィールを取得します
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.UserResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	// TODO: JWT認証ミドルウェアからユーザーIDを取得
	userIDStr := c.GetHeader("X-User-ID") // 暫定的な実装
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Authentication required", ""))
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid user ID", ""))
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewErrorResponse("User not found", ""))
		return
	}

	c.JSON(http.StatusOK, response.NewUserResponse(user))
}

// UpdateProfile プロフィール更新
// @Summary プロフィール更新
// @Description 認証されたユーザーのプロフィールを更新します
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body request.UpdateProfileRequest true "Update Profile Request"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /auth/profile [put]
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	var req request.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request format", err.Error()))
		return
	}

	// TODO: JWT認証ミドルウェアからユーザーIDを取得
	userIDStr := c.GetHeader("X-User-ID") // 暫定的な実装
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Authentication required", ""))
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid user ID", ""))
		return
	}

	// バリデーション
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Name is required", ""))
		return
	}

	err = h.userService.Update(c.Request.Context(), userID, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to update profile", ""))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Profile updated successfully"))
}

// UpdatePassword パスワード更新
// @Summary パスワード更新
// @Description 認証されたユーザーのパスワードを更新します
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body request.UpdatePasswordRequest true "Update Password Request"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /auth/password [put]
func (h *AuthHandler) UpdatePassword(c *gin.Context) {
	var req request.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request format", err.Error()))
		return
	}

	// TODO: JWT認証ミドルウェアからユーザーIDを取得
	userIDStr := c.GetHeader("X-User-ID") // 暫定的な実装
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Authentication required", ""))
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid user ID", ""))
		return
	}

	// バリデーション
	if req.CurrentPassword == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Current password is required", ""))
		return
	}
	if req.NewPassword == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("New password is required", ""))
		return
	}

	err = h.userService.UpdatePassword(c.Request.Context(), userID, req.CurrentPassword, req.NewPassword)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Failed to update password", ""))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Password updated successfully"))
}