package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yoshiken/go-hands-on/ent"
	"github.com/yoshiken/go-hands-on/internal/request"
	"github.com/yoshiken/go-hands-on/internal/response"
	"github.com/yoshiken/go-hands-on/internal/service"
)

// LinkHandler リンクハンドラー
type LinkHandler struct {
	linkService *service.LinkService
}

// NewLinkHandler リンクハンドラーを作成
func NewLinkHandler(linkService *service.LinkService) *LinkHandler {
	return &LinkHandler{
		linkService: linkService,
	}
}

// Create リンク作成
// @Summary リンク作成
// @Description 新しいリンクを作成します
// @Tags links
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body request.CreateLinkRequest true "Create Link Request"
// @Success 201 {object} response.LinkResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /links [post]
func (h *LinkHandler) Create(c *gin.Context) {
	var req request.CreateLinkRequest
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
	if req.URL == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("URL is required", ""))
		return
	}
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Title is required", ""))
		return
	}

	// リンク作成
	link, err := h.linkService.Create(c.Request.Context(), userID, req.URL, req.Title, req.Description, req.Category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to create link", ""))
		return
	}

	c.JSON(http.StatusCreated, response.NewLinkResponse(link))
}

// GetByID IDでリンク取得
// @Summary リンク詳細取得
// @Description IDでリンクの詳細を取得します
// @Tags links
// @Produce json
// @Param id path int true "Link ID"
// @Success 200 {object} response.LinkResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /links/{id} [get]
func (h *LinkHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid link ID", ""))
		return
	}

	link, err := h.linkService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewErrorResponse("Link not found", ""))
		return
	}

	c.JSON(http.StatusOK, response.NewLinkResponse(link))
}

// List リンク一覧取得
// @Summary リンク一覧取得
// @Description リンクの一覧を取得します
// @Tags links
// @Produce json
// @Param offset query int false "Offset" default(0)
// @Param limit query int false "Limit" default(10)
// @Param category query string false "Category"
// @Param search query string false "Search keyword"
// @Success 200 {object} response.LinkListResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /links [get]
func (h *LinkHandler) List(c *gin.Context) {
	// パラメータ取得
	offsetStr := c.DefaultQuery("offset", "0")
	limitStr := c.DefaultQuery("limit", "10")
	category := c.Query("category")
	search := c.Query("search")

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid offset", ""))
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid limit", ""))
		return
	}

	// パラメータに応じてリンクを取得
	var links []*ent.Link
	if search != "" {
		links, err = h.linkService.Search(c.Request.Context(), search, offset, limit)
	} else if category != "" {
		links, err = h.linkService.GetByCategory(c.Request.Context(), category, offset, limit)
	} else {
		links, err = h.linkService.List(c.Request.Context(), offset, limit)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to get links", ""))
		return
	}

	c.JSON(http.StatusOK, response.NewLinkListResponse(links))
}

// GetByUserID ユーザーのリンク一覧取得
// @Summary ユーザーのリンク一覧取得
// @Description 指定されたユーザーのリンク一覧を取得します
// @Tags links
// @Produce json
// @Security BearerAuth
// @Param offset query int false "Offset" default(0)
// @Param limit query int false "Limit" default(10)
// @Success 200 {object} response.LinkListResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /links/my [get]
func (h *LinkHandler) GetMyLinks(c *gin.Context) {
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

	// パラメータ取得
	offsetStr := c.DefaultQuery("offset", "0")
	limitStr := c.DefaultQuery("limit", "10")

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid offset", ""))
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid limit", ""))
		return
	}

	links, err := h.linkService.GetByUserID(c.Request.Context(), userID, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to get links", ""))
		return
	}

	c.JSON(http.StatusOK, response.NewLinkListResponse(links))
}

// Update リンク更新
// @Summary リンク更新
// @Description リンクを更新します
// @Tags links
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Link ID"
// @Param body body request.UpdateLinkRequest true "Update Link Request"
// @Success 200 {object} response.LinkResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /links/{id} [put]
func (h *LinkHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid link ID", ""))
		return
	}

	var req request.UpdateLinkRequest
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

	// 所有権確認
	err = h.linkService.ValidateOwnership(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusForbidden, response.NewErrorResponse("You are not the owner of this link", ""))
		return
	}

	// バリデーション
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Title is required", ""))
		return
	}

	// リンク更新
	link, err := h.linkService.Update(c.Request.Context(), id, req.Title, req.Description, req.Category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to update link", ""))
		return
	}

	c.JSON(http.StatusOK, response.NewLinkResponse(link))
}

// Delete リンク削除
// @Summary リンク削除
// @Description リンクを削除します
// @Tags links
// @Produce json
// @Security BearerAuth
// @Param id path int true "Link ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /links/{id} [delete]
func (h *LinkHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid link ID", ""))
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

	// 所有権確認
	err = h.linkService.ValidateOwnership(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusForbidden, response.NewErrorResponse("You are not the owner of this link", ""))
		return
	}

	// リンク削除
	err = h.linkService.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to delete link", ""))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Link deleted successfully"))
}