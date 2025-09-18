package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yoshiken/go-hands-on/ent/enttest"
	"github.com/yoshiken/go-hands-on/internal/repository"
	_ "github.com/mattn/go-sqlite3"
)

func TestLinkService_Create_should_create_link_with_all_fields(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	// テスト用ユーザー作成
	user, err := userRepo.Create(ctx, "test@example.com", "password", "Test User")
	require.NoError(t, err)

	url := "https://example.com"
	title := "Example Link"
	description := "Test description"
	category := "technology"

	// Act
	link, err := linkService.Create(ctx, user.ID, url, title, &description, &category)

	// Assert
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
}

func TestLinkService_Create_should_create_link_with_minimal_fields(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	// テスト用ユーザー作成
	user, err := userRepo.Create(ctx, "minimal@example.com", "password", "Minimal User")
	require.NoError(t, err)

	url := "https://minimal.com"
	title := "Minimal Link"

	// Act
	link, err := linkService.Create(ctx, user.ID, url, title, nil, nil)

	// Assert
	require.NoError(t, err)
	assert.NotNil(t, link)
	assert.Equal(t, url, link.URL)
	assert.Equal(t, title, link.Title)
	assert.Nil(t, link.Description)
	assert.Nil(t, link.Category)
}

func TestLinkService_GetByUserID_should_return_only_users_links(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	// 2人のユーザーを作成
	user1, err := userRepo.Create(ctx, "user1@example.com", "password", "User 1")
	require.NoError(t, err)
	user2, err := userRepo.Create(ctx, "user2@example.com", "password", "User 2")
	require.NoError(t, err)

	// User1のリンクを3個作成
	expectedLinksCount := 3
	for i := 0; i < expectedLinksCount; i++ {
		_, err := linkService.Create(ctx, user1.ID,
			fmt.Sprintf("https://user1-link%d.com", i),
			fmt.Sprintf("User1 Link %d", i), nil, nil)
		require.NoError(t, err)
	}

	// User2のリンクを1個作成
	_, err = linkService.Create(ctx, user2.ID, "https://user2-link.com", "User2 Link", nil, nil)
	require.NoError(t, err)

	// Act
	user1Links, err := linkService.GetByUserID(ctx, user1.ID, 0, 10)

	// Assert
	require.NoError(t, err)
	assert.Len(t, user1Links, expectedLinksCount, "User1のリンク数が期待値と異なる")

	// 全てのリンクがUser1のものであることを確認
	for _, link := range user1Links {
		assert.Equal(t, user1.ID, link.UserID, "他のユーザーのリンクが含まれている")
	}
}

func TestLinkService_GetByUserID_should_handle_pagination_correctly(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	user, err := userRepo.Create(ctx, "pagination@example.com", "password", "Pagination User")
	require.NoError(t, err)

	totalLinks := 5
	// 5個のリンクを作成
	for i := 0; i < totalLinks; i++ {
		_, err := linkService.Create(ctx, user.ID,
			fmt.Sprintf("https://page%d.com", i),
			fmt.Sprintf("Page Link %d", i), nil, nil)
		require.NoError(t, err)
	}

	// Act & Assert
	// 最初の2件を取得
	links, err := linkService.GetByUserID(ctx, user.ID, 0, 2)
	require.NoError(t, err)
	assert.Len(t, links, 2, "最初のページのリンク数が正しくない")

	// 2件目から2件を取得
	links, err = linkService.GetByUserID(ctx, user.ID, 2, 2)
	require.NoError(t, err)
	assert.Len(t, links, 2, "2番目のページのリンク数が正しくない")

	// 4件目から10件を取得（実際は1件のみ）
	links, err = linkService.GetByUserID(ctx, user.ID, 4, 10)
	require.NoError(t, err)
	assert.Len(t, links, 1, "最後のページのリンク数が正しくない")
}

func TestLinkService_Search_should_find_links_by_title(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	user, err := userRepo.Create(ctx, "search@example.com", "password", "Search User")
	require.NoError(t, err)

	// 検索対象となるリンクを作成
	targetTitle := "Go Programming Guide"
	_, err = linkService.Create(ctx, user.ID, "https://golang.org", targetTitle, nil, nil)
	require.NoError(t, err)

	// 検索対象にならないリンクを作成
	_, err = linkService.Create(ctx, user.ID, "https://python.org", "Python Tutorial", nil, nil)
	require.NoError(t, err)

	// Act
	links, err := linkService.Search(ctx, "Go", 0, 10)

	// Assert
	require.NoError(t, err)
	assert.Len(t, links, 1, "検索結果の数が期待値と異なる")
	assert.Contains(t, links[0].Title, "Go", "検索キーワードがタイトルに含まれていない")
}

func TestLinkService_Search_should_find_links_by_description(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	user, err := userRepo.Create(ctx, "desc-search@example.com", "password", "Desc Search User")
	require.NoError(t, err)

	// 説明文で検索対象となるリンクを作成
	description := "This is about machine learning algorithms"
	_, err = linkService.Create(ctx, user.ID, "https://ml.com", "ML Site", &description, nil)
	require.NoError(t, err)

	// 検索対象にならないリンクを作成
	otherDesc := "Web development tutorial"
	_, err = linkService.Create(ctx, user.ID, "https://web.com", "Web Site", &otherDesc, nil)
	require.NoError(t, err)

	// Act
	links, err := linkService.Search(ctx, "machine", 0, 10)

	// Assert
	require.NoError(t, err)
	assert.Len(t, links, 1, "説明文での検索結果が期待値と異なる")
	assert.Contains(t, *links[0].Description, "machine", "検索キーワードが説明文に含まれていない")
}

func TestLinkService_Search_should_return_empty_when_no_matches(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	user, err := userRepo.Create(ctx, "nomatch@example.com", "password", "No Match User")
	require.NoError(t, err)

	// いくつかリンクを作成
	_, err = linkService.Create(ctx, user.ID, "https://example1.com", "Example 1", nil, nil)
	require.NoError(t, err)
	_, err = linkService.Create(ctx, user.ID, "https://example2.com", "Example 2", nil, nil)
	require.NoError(t, err)

	// Act
	links, err := linkService.Search(ctx, "nonexistentkeyword", 0, 10)

	// Assert
	require.NoError(t, err)
	assert.Len(t, links, 0, "マッチしないキーワードで結果が返された")
}

func TestLinkService_ValidateOwnership_should_return_nil_when_user_owns_link(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	user, err := userRepo.Create(ctx, "owner@example.com", "password", "Owner User")
	require.NoError(t, err)

	link, err := linkService.Create(ctx, user.ID, "https://owned.com", "Owned Link", nil, nil)
	require.NoError(t, err)

	// Act
	err = linkService.ValidateOwnership(ctx, link.ID, user.ID)

	// Assert
	assert.NoError(t, err, "正しい所有者なのに所有権の検証でエラーが発生")
}

func TestLinkService_ValidateOwnership_should_return_error_when_user_does_not_own_link(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	owner, err := userRepo.Create(ctx, "owner@example.com", "password", "Owner User")
	require.NoError(t, err)
	otherUser, err := userRepo.Create(ctx, "other@example.com", "password", "Other User")
	require.NoError(t, err)

	link, err := linkService.Create(ctx, owner.ID, "https://owned.com", "Owned Link", nil, nil)
	require.NoError(t, err)

	// Act
	err = linkService.ValidateOwnership(ctx, link.ID, otherUser.ID)

	// Assert
	assert.Error(t, err, "他のユーザーなのに所有権の検証が通った")
	assert.Contains(t, err.Error(), "is not the owner", "適切なエラーメッセージが含まれていない")
}

func TestLinkService_Update_should_update_all_fields_correctly(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	user, err := userRepo.Create(ctx, "update@example.com", "password", "Update User")
	require.NoError(t, err)

	// 初期リンクを作成
	originalTitle := "Original Title"
	originalDesc := "Original Description"
	originalCategory := "original"
	link, err := linkService.Create(ctx, user.ID, "https://update.com", originalTitle, &originalDesc, &originalCategory)
	require.NoError(t, err)

	// Act
	newTitle := "Updated Title"
	newDesc := "Updated Description"
	newCategory := "updated"
	updatedLink, err := linkService.Update(ctx, link.ID, newTitle, &newDesc, &newCategory)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, newTitle, updatedLink.Title, "タイトルが更新されていない")
	assert.NotNil(t, updatedLink.Description)
	assert.Equal(t, newDesc, *updatedLink.Description, "説明が更新されていない")
	assert.NotNil(t, updatedLink.Category)
	assert.Equal(t, newCategory, *updatedLink.Category, "カテゴリが更新されていない")

	// 更新日時が変更されていることを確認
	assert.True(t, updatedLink.UpdatedAt.After(link.UpdatedAt), "更新日時が更新されていない")
}

func TestLinkService_Update_should_clear_optional_fields_when_nil(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	user, err := userRepo.Create(ctx, "clear@example.com", "password", "Clear User")
	require.NoError(t, err)

	// 初期リンクを作成（オプション項目あり）
	desc := "Will be cleared"
	category := "will-be-cleared"
	link, err := linkService.Create(ctx, user.ID, "https://clear.com", "Title", &desc, &category)
	require.NoError(t, err)

	// 初期状態の確認
	assert.NotNil(t, link.Description, "初期状態で説明がnilになっている")
	assert.NotNil(t, link.Category, "初期状態でカテゴリがnilになっている")

	// Act - nilで更新
	updatedLink, err := linkService.Update(ctx, link.ID, "Updated Title", nil, nil)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "Updated Title", updatedLink.Title)
	assert.Nil(t, updatedLink.Description, "説明がクリアされていない")
	assert.Nil(t, updatedLink.Category, "カテゴリがクリアされていない")
}

func TestLinkService_Delete_should_remove_link_completely(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	user, err := userRepo.Create(ctx, "delete@example.com", "password", "Delete User")
	require.NoError(t, err)

	link, err := linkService.Create(ctx, user.ID, "https://delete.com", "Delete Link", nil, nil)
	require.NoError(t, err)

	// 削除前の存在確認
	_, err = linkService.GetByID(ctx, link.ID)
	assert.NoError(t, err, "削除前にリンクが存在しない")

	// Act
	err = linkService.Delete(ctx, link.ID)

	// Assert
	require.NoError(t, err)

	// 削除後の確認
	_, err = linkService.GetByID(ctx, link.ID)
	assert.Error(t, err, "削除後にリンクが取得できてしまう")
}

func TestLinkService_CountByUserID_should_return_correct_count(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	user, err := userRepo.Create(ctx, "count@example.com", "password", "Count User")
	require.NoError(t, err)

	// 初期状態は0件
	count, err := linkService.CountByUserID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "初期状態でリンク数が0でない")

	expectedCount := 3
	// リンクを3個作成
	for i := 0; i < expectedCount; i++ {
		_, err := linkService.Create(ctx, user.ID,
			fmt.Sprintf("https://count%d.com", i),
			fmt.Sprintf("Count Link %d", i), nil, nil)
		require.NoError(t, err)
	}

	// Act
	count, err = linkService.CountByUserID(ctx, user.ID)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedCount, count, "リンク数が期待値と一致しない")
}

func TestLinkService_IsOwner_should_return_true_only_for_owner(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	userRepo := repository.NewUserRepository(client)
	linkRepo := repository.NewLinkRepository(client)
	linkService := NewLinkService(linkRepo)
	ctx := context.Background()

	owner, err := userRepo.Create(ctx, "owner@example.com", "password", "Owner")
	require.NoError(t, err)
	notOwner, err := userRepo.Create(ctx, "notowner@example.com", "password", "Not Owner")
	require.NoError(t, err)

	link, err := linkService.Create(ctx, owner.ID, "https://ownership.com", "Ownership Link", nil, nil)
	require.NoError(t, err)

	// Act & Assert
	// 所有者の場合
	isOwner, err := linkService.IsOwner(ctx, link.ID, owner.ID)
	require.NoError(t, err)
	assert.True(t, isOwner, "所有者なのにfalseが返された")

	// 非所有者の場合
	isOwner, err = linkService.IsOwner(ctx, link.ID, notOwner.ID)
	require.NoError(t, err)
	assert.False(t, isOwner, "非所有者なのにtrueが返された")

	// 存在しないリンクの場合
	isOwner, err = linkService.IsOwner(ctx, 999999, owner.ID)
	require.NoError(t, err)
	assert.False(t, isOwner, "存在しないリンクでtrueが返された")
}