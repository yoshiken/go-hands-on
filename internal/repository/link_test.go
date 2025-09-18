package repository

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yoshiken/go-hands-on/ent/enttest"
	_ "github.com/mattn/go-sqlite3"
)

func TestLinkRepository_Create(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := NewUserRepository(client)
	linkRepo := NewLinkRepository(client)
	ctx := context.Background()

	t.Run("正常系: リンク作成", func(t *testing.T) {
		// テスト用ユーザー作成
		user, err := userRepo.Create(ctx, "test@example.com", "password", "Test User")
		require.NoError(t, err)

		url := "https://example.com"
		title := "Example Link"
		description := "Test description"
		category := "technology"

		link, err := linkRepo.Create(ctx, user.ID, url, title, &description, &category)

		require.NoError(t, err)
		assert.NotNil(t, link)
		assert.NotZero(t, link.ID)
		assert.Equal(t, user.ID, link.UserID)
		assert.Equal(t, url, link.URL)
		assert.Equal(t, title, link.Title)
		assert.NotNil(t, link.Description)
		assert.Equal(t, description, *link.Description)
		assert.NotNil(t, link.Category)
		assert.Equal(t, category, *link.Category)
		assert.NotZero(t, link.CreatedAt)
		assert.NotZero(t, link.UpdatedAt)
	})

	t.Run("正常系: オプション項目なしでリンク作成", func(t *testing.T) {
		// テスト用ユーザー作成
		user, err := userRepo.Create(ctx, "test2@example.com", "password", "Test User 2")
		require.NoError(t, err)

		url := "https://example2.com"
		title := "Example Link 2"

		link, err := linkRepo.Create(ctx, user.ID, url, title, nil, nil)

		require.NoError(t, err)
		assert.NotNil(t, link)
		assert.Equal(t, user.ID, link.UserID)
		assert.Equal(t, url, link.URL)
		assert.Equal(t, title, link.Title)
		assert.Nil(t, link.Description)
		assert.Nil(t, link.Category)
	})
}

func TestLinkRepository_GetByID(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := NewUserRepository(client)
	linkRepo := NewLinkRepository(client)
	ctx := context.Background()

	t.Run("正常系: ID でリンク取得", func(t *testing.T) {
		// テスト用ユーザー作成
		user, err := userRepo.Create(ctx, "getbyid@example.com", "password", "Test User")
		require.NoError(t, err)

		// テスト用リンク作成
		title := "Get By ID Link"
		createdLink, err := linkRepo.Create(ctx, user.ID, "https://getbyid.com", title, nil, nil)
		require.NoError(t, err)

		// 取得テスト
		link, err := linkRepo.GetByID(ctx, createdLink.ID)
		require.NoError(t, err)
		assert.Equal(t, createdLink.ID, link.ID)
		assert.Equal(t, title, link.Title)
		assert.NotNil(t, link.Edges.User)
		assert.Equal(t, user.ID, link.Edges.User.ID)
	})

	t.Run("異常系: 存在しないID", func(t *testing.T) {
		_, err := linkRepo.GetByID(ctx, 999999)
		assert.Error(t, err)
	})
}

func TestLinkRepository_GetByUserID(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := NewUserRepository(client)
	linkRepo := NewLinkRepository(client)
	ctx := context.Background()

	t.Run("正常系: ユーザーIDでリンク一覧取得", func(t *testing.T) {
		// テスト用ユーザー作成
		user1, err := userRepo.Create(ctx, "user1@example.com", "password", "User 1")
		require.NoError(t, err)
		user2, err := userRepo.Create(ctx, "user2@example.com", "password", "User 2")
		require.NoError(t, err)

		// User1 のリンクを3個作成
		for i := 1; i <= 3; i++ {
			_, err := linkRepo.Create(ctx, user1.ID, fmt.Sprintf("https://user1-link%d.com", i), fmt.Sprintf("User1 Link %d", i), nil, nil)
			require.NoError(t, err)
		}

		// User2 のリンクを1個作成
		_, err = linkRepo.Create(ctx, user2.ID, "https://user2-link1.com", "User2 Link 1", nil, nil)
		require.NoError(t, err)

		// User1 のリンク取得
		links, err := linkRepo.GetByUserID(ctx, user1.ID, 0, 10)
		require.NoError(t, err)
		assert.Len(t, links, 3)

		// User2 のリンク取得
		links, err = linkRepo.GetByUserID(ctx, user2.ID, 0, 10)
		require.NoError(t, err)
		assert.Len(t, links, 1)

		// ページネーションテスト
		links, err = linkRepo.GetByUserID(ctx, user1.ID, 1, 1)
		require.NoError(t, err)
		assert.Len(t, links, 1)
	})
}

func TestLinkRepository_GetByCategory(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := NewUserRepository(client)
	linkRepo := NewLinkRepository(client)
	ctx := context.Background()

	t.Run("正常系: カテゴリでリンク一覧取得", func(t *testing.T) {
		// テスト用ユーザー作成
		user, err := userRepo.Create(ctx, "category@example.com", "password", "Category User")
		require.NoError(t, err)

		techCategory := "technology"
		newsCategory := "news"

		// technology カテゴリのリンクを2個作成
		for i := 1; i <= 2; i++ {
			_, err := linkRepo.Create(ctx, user.ID, fmt.Sprintf("https://tech%d.com", i), fmt.Sprintf("Tech Link %d", i), nil, &techCategory)
			require.NoError(t, err)
		}

		// news カテゴリのリンクを1個作成
		_, err = linkRepo.Create(ctx, user.ID, "https://news1.com", "News Link 1", nil, &newsCategory)
		require.NoError(t, err)

		// technology カテゴリのリンク取得
		links, err := linkRepo.GetByCategory(ctx, techCategory, 0, 10)
		require.NoError(t, err)
		assert.Len(t, links, 2)

		// news カテゴリのリンク取得
		links, err = linkRepo.GetByCategory(ctx, newsCategory, 0, 10)
		require.NoError(t, err)
		assert.Len(t, links, 1)
	})
}

func TestLinkRepository_Search(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := NewUserRepository(client)
	linkRepo := NewLinkRepository(client)
	ctx := context.Background()

	t.Run("正常系: キーワード検索", func(t *testing.T) {
		// テスト用ユーザー作成
		user, err := userRepo.Create(ctx, "search@example.com", "password", "Search User")
		require.NoError(t, err)

		description1 := "This is about Go programming"
		description2 := "JavaScript tutorial"

		// テスト用リンク作成
		_, err = linkRepo.Create(ctx, user.ID, "https://golang.org", "Go Programming", &description1, nil)
		require.NoError(t, err)
		_, err = linkRepo.Create(ctx, user.ID, "https://javascript.info", "JavaScript Tutorial", &description2, nil)
		require.NoError(t, err)
		_, err = linkRepo.Create(ctx, user.ID, "https://python.org", "Python Guide", nil, nil)
		require.NoError(t, err)

		// タイトル検索
		links, err := linkRepo.Search(ctx, "Go", 0, 10)
		require.NoError(t, err)
		assert.Len(t, links, 1)
		assert.Contains(t, links[0].Title, "Go")

		// 説明文検索
		links, err = linkRepo.Search(ctx, "programming", 0, 10)
		require.NoError(t, err)
		assert.Len(t, links, 1)

		// URL検索
		links, err = linkRepo.Search(ctx, "javascript", 0, 10)
		require.NoError(t, err)
		assert.Len(t, links, 1)

		// マッチしないキーワード
		links, err = linkRepo.Search(ctx, "nonexistent", 0, 10)
		require.NoError(t, err)
		assert.Len(t, links, 0)
	})
}

func TestLinkRepository_Update(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := NewUserRepository(client)
	linkRepo := NewLinkRepository(client)
	ctx := context.Background()

	t.Run("正常系: リンク更新", func(t *testing.T) {
		// テスト用ユーザー作成
		user, err := userRepo.Create(ctx, "update@example.com", "password", "Update User")
		require.NoError(t, err)

		// テスト用リンク作成
		originalTitle := "Original Title"
		originalDesc := "Original Description"
		originalCategory := "original"
		createdLink, err := linkRepo.Create(ctx, user.ID, "https://update.com", originalTitle, &originalDesc, &originalCategory)
		require.NoError(t, err)

		// 更新
		newTitle := "Updated Title"
		newDesc := "Updated Description"
		newCategory := "updated"
		updatedLink, err := linkRepo.Update(ctx, createdLink.ID, newTitle, &newDesc, &newCategory)
		require.NoError(t, err)

		assert.Equal(t, newTitle, updatedLink.Title)
		assert.NotNil(t, updatedLink.Description)
		assert.Equal(t, newDesc, *updatedLink.Description)
		assert.NotNil(t, updatedLink.Category)
		assert.Equal(t, newCategory, *updatedLink.Category)
		assert.True(t, updatedLink.UpdatedAt.After(updatedLink.CreatedAt))
	})

	t.Run("正常系: オプション項目をnilで更新", func(t *testing.T) {
		// テスト用ユーザー作成
		user, err := userRepo.Create(ctx, "update2@example.com", "password", "Update User 2")
		require.NoError(t, err)

		// テスト用リンク作成
		desc := "Will be cleared"
		category := "will-be-cleared"
		createdLink, err := linkRepo.Create(ctx, user.ID, "https://update2.com", "Title", &desc, &category)
		require.NoError(t, err)

		// nil で更新
		updatedLink, err := linkRepo.Update(ctx, createdLink.ID, "Updated Title", nil, nil)
		require.NoError(t, err)

		assert.Equal(t, "Updated Title", updatedLink.Title)
		assert.Nil(t, updatedLink.Description)
		assert.Nil(t, updatedLink.Category)
	})
}

func TestLinkRepository_Delete(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := NewUserRepository(client)
	linkRepo := NewLinkRepository(client)
	ctx := context.Background()

	t.Run("正常系: リンク削除", func(t *testing.T) {
		// テスト用ユーザー作成
		user, err := userRepo.Create(ctx, "delete@example.com", "password", "Delete User")
		require.NoError(t, err)

		// テスト用リンク作成
		createdLink, err := linkRepo.Create(ctx, user.ID, "https://delete.com", "Delete Link", nil, nil)
		require.NoError(t, err)

		// 削除
		err = linkRepo.Delete(ctx, createdLink.ID)
		require.NoError(t, err)

		// 削除確認
		_, err = linkRepo.GetByID(ctx, createdLink.ID)
		assert.Error(t, err)
	})
}

func TestLinkRepository_CountByUserID(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := NewUserRepository(client)
	linkRepo := NewLinkRepository(client)
	ctx := context.Background()

	t.Run("正常系: ユーザーのリンク数カウント", func(t *testing.T) {
		// テスト用ユーザー作成
		user, err := userRepo.Create(ctx, "count@example.com", "password", "Count User")
		require.NoError(t, err)

		// 初期状態は0
		count, err := linkRepo.CountByUserID(ctx, user.ID)
		require.NoError(t, err)
		assert.Equal(t, 0, count)

		// リンクを3個作成
		for i := 1; i <= 3; i++ {
			_, err := linkRepo.Create(ctx, user.ID, fmt.Sprintf("https://count%d.com", i), fmt.Sprintf("Count Link %d", i), nil, nil)
			require.NoError(t, err)
		}

		// カウント確認
		count, err = linkRepo.CountByUserID(ctx, user.ID)
		require.NoError(t, err)
		assert.Equal(t, 3, count)
	})
}

func TestLinkRepository_IsOwner(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := NewUserRepository(client)
	linkRepo := NewLinkRepository(client)
	ctx := context.Background()

	t.Run("正常系: 所有者確認", func(t *testing.T) {
		// テスト用ユーザー作成
		user1, err := userRepo.Create(ctx, "owner1@example.com", "password", "Owner User 1")
		require.NoError(t, err)
		user2, err := userRepo.Create(ctx, "owner2@example.com", "password", "Owner User 2")
		require.NoError(t, err)

		// User1 のリンク作成
		link, err := linkRepo.Create(ctx, user1.ID, "https://owner.com", "Owner Link", nil, nil)
		require.NoError(t, err)

		// 所有者確認
		isOwner, err := linkRepo.IsOwner(ctx, link.ID, user1.ID)
		require.NoError(t, err)
		assert.True(t, isOwner)

		// 非所有者確認
		isOwner, err = linkRepo.IsOwner(ctx, link.ID, user2.ID)
		require.NoError(t, err)
		assert.False(t, isOwner)

		// 存在しないリンク
		isOwner, err = linkRepo.IsOwner(ctx, 999999, user1.ID)
		require.NoError(t, err)
		assert.False(t, isOwner)
	})
}