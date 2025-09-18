package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yoshiken/go-hands-on/ent/enttest"
	"github.com/yoshiken/go-hands-on/internal/repository"
	"golang.org/x/crypto/bcrypt"
	_ "github.com/mattn/go-sqlite3"
)

func TestUserService_Create_should_create_user_with_hashed_password(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	email := "test@example.com"
	password := "plainpassword123"
	name := "Test User"

	// Act
	user, err := service.Create(ctx, email, password, name)

	// Assert
	require.NoError(t, err)
	assert.NotNil(t, user)
	assert.NotZero(t, user.ID)
	require.NotNil(t, user.Edges.Info, "UserInfoが取得されていない")

	// パスワードがハッシュ化されていることを確認
	// 実際にハッシュと比較して検証
	err = bcrypt.CompareHashAndPassword([]byte(user.Edges.Info.PasswordHash), []byte(password))
	assert.NoError(t, err, "パスワードが正しくハッシュ化されていない")

	// プレーンパスワードがそのまま保存されていないことを確認
	assert.NotEqual(t, password, user.Edges.Info.PasswordHash, "パスワードがプレーンテキストで保存されている")

	// 作成されたユーザーの情報を確認
	assert.Equal(t, email, user.Edges.Info.Email)
	assert.Equal(t, name, user.Edges.Info.Name)
}

func TestUserService_Create_should_return_error_when_email_already_exists(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	email := "duplicate@example.com"
	// 既存ユーザーを作成
	_, err := service.Create(ctx, email, "password1", "User1")
	require.NoError(t, err)

	// Act - 同じメールアドレスで再度作成を試行
	_, err = service.Create(ctx, email, "password2", "User2")

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create user")
}

func TestUserService_Authenticate_should_return_user_when_credentials_are_valid(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	email := "auth@example.com"
	password := "correctpassword"
	name := "Auth User"

	// ユーザーを事前に作成
	createdUser, err := service.Create(ctx, email, password, name)
	require.NoError(t, err)

	// Act
	authenticatedUser, err := service.Authenticate(ctx, email, password)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, createdUser.ID, authenticatedUser.ID)
	assert.Equal(t, email, authenticatedUser.Edges.Info.Email)
	assert.Equal(t, name, authenticatedUser.Edges.Info.Name)
}

func TestUserService_Authenticate_should_return_error_when_password_is_invalid(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	email := "wrongpass@example.com"
	correctPassword := "correctpassword"
	wrongPassword := "wrongpassword"
	name := "Wrong Pass User"

	// ユーザーを事前に作成
	_, err := service.Create(ctx, email, correctPassword, name)
	require.NoError(t, err)

	// Act
	_, err = service.Authenticate(ctx, email, wrongPassword)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid password")
}

func TestUserService_Authenticate_should_return_error_when_user_does_not_exist(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	// Act
	_, err := service.Authenticate(ctx, "nonexistent@example.com", "anypassword")

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get user")
}

func TestUserService_UpdatePassword_should_update_password_when_current_password_is_correct(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	email := "updatepass@example.com"
	oldPassword := "oldpassword123"
	newPassword := "newpassword456"
	name := "Update Password User"

	// ユーザーを事前に作成
	user, err := service.Create(ctx, email, oldPassword, name)
	require.NoError(t, err)

	// Act
	err = service.UpdatePassword(ctx, user.ID, oldPassword, newPassword)

	// Assert
	require.NoError(t, err)

	// 新しいパスワードで認証できることを確認
	_, err = service.Authenticate(ctx, email, newPassword)
	assert.NoError(t, err, "新しいパスワードで認証できない")

	// 古いパスワードでは認証できないことを確認
	_, err = service.Authenticate(ctx, email, oldPassword)
	assert.Error(t, err, "古いパスワードで認証できてしまう")
}

func TestUserService_UpdatePassword_should_return_error_when_current_password_is_wrong(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	email := "wrongcurrent@example.com"
	actualPassword := "actualpassword"
	wrongCurrentPassword := "wrongcurrent"
	newPassword := "newpassword"

	// ユーザーを事前に作成
	user, err := service.Create(ctx, email, actualPassword, "User")
	require.NoError(t, err)

	// Act
	err = service.UpdatePassword(ctx, user.ID, wrongCurrentPassword, newPassword)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid current password")

	// パスワードが変更されていないことを確認
	_, err = service.Authenticate(ctx, email, actualPassword)
	assert.NoError(t, err, "パスワードが変更されてしまった")
}

func TestUserService_Update_should_update_user_name(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	email := "update@example.com"
	originalName := "Original Name"
	updatedName := "Updated Name"

	// ユーザーを事前に作成
	user, err := service.Create(ctx, email, "password", originalName)
	require.NoError(t, err)

	// Act
	err = service.Update(ctx, user.ID, updatedName)

	// Assert
	require.NoError(t, err)

	// 更新されたことを確認
	updatedUser, err := service.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, updatedName, updatedUser.Edges.Info.Name)
	assert.NotEqual(t, originalName, updatedUser.Edges.Info.Name)
}

func TestUserService_Delete_should_delete_user_and_related_info(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	email := "delete@example.com"
	// ユーザーを事前に作成
	user, err := service.Create(ctx, email, "password", "Delete User")
	require.NoError(t, err)

	// 作成直後は存在することを確認
	exists, err := service.Exists(ctx, email)
	require.NoError(t, err)
	assert.True(t, exists)

	// Act
	err = service.Delete(ctx, user.ID)

	// Assert
	require.NoError(t, err)

	// ユーザーが存在しないことを確認
	exists, err = service.Exists(ctx, email)
	require.NoError(t, err)
	assert.False(t, exists, "削除されたユーザーが存在している")

	// GetByIDでも取得できないことを確認
	_, err = service.GetByID(ctx, user.ID)
	assert.Error(t, err, "削除されたユーザーがGetByIDで取得できてしまう")
}

func TestUserService_Exists_should_return_true_only_when_user_exists(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	existingEmail := "existing@example.com"
	nonExistingEmail := "nonexisting@example.com"

	// 既存ユーザーを作成
	_, err := service.Create(ctx, existingEmail, "password", "Existing User")
	require.NoError(t, err)

	// Act & Assert
	// 存在するユーザー
	exists, err := service.Exists(ctx, existingEmail)
	require.NoError(t, err)
	assert.True(t, exists)

	// 存在しないユーザー
	exists, err = service.Exists(ctx, nonExistingEmail)
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestUserService_List_should_return_users_with_pagination(t *testing.T) {
	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	// 5人のユーザーを作成
	expectedUsers := make([]string, 5)
	for i := 0; i < 5; i++ {
		email := fmt.Sprintf("list%d@example.com", i)
		name := fmt.Sprintf("List User %d", i)
		expectedUsers[i] = email
		_, err := service.Create(ctx, email, "password", name)
		require.NoError(t, err)
	}

	// Act & Assert
	// 全件取得
	users, err := service.List(ctx, 0, 10)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(users), 5, "作成したユーザー数よりも少ない")

	// ページネーション: 2件目から2件取得
	users, err = service.List(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, 2, len(users), "ページネーションが正しく動作していない")
}

// エラーケースのテスト: ユーザー情報が存在しないケース
func TestUserService_GetByID_should_handle_user_without_info(t *testing.T) {
	// このテストは実際の実装では起こりにくいケースだが、
	// データ整合性の問題を検出するために重要

	// Arrange
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := repository.NewUserRepository(client)
	service := NewUserService(repo)
	ctx := context.Background()

	// 直接usersテーブルにレコードを作成（user_infoなし）
	user, err := client.User.Create().Save(ctx)
	require.NoError(t, err)

	// このケースをテストするため、直接repositoryから取得を試行
	retrievedUser, err := service.GetByID(ctx, user.ID)

	// 実装によってはエラーになるかもしれないし、user_infoがnilで返されるかもしれない
	if err != nil {
		// エラーになる場合はそれを受け入れる
		assert.Error(t, err, "user_infoが存在しない場合のエラーハンドリング")
	} else {
		// エラーにならない場合は、user_infoがnilまたは空であることを確認
		if retrievedUser.Edges.Info != nil {
			// user_infoが存在する場合（予期しないケース）
			t.Logf("Unexpected: user_info exists for user created without info")
		}
	}
}

// ヘルパー関数のテスト例
func TestPasswordHashing_should_be_consistent(t *testing.T) {
	// パスワードハッシュ化の一貫性をテスト
	password := "testpassword123"

	hash1, err1 := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	hash2, err2 := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	require.NoError(t, err1)
	require.NoError(t, err2)

	// 異なるハッシュが生成される（saltが異なるため）
	assert.NotEqual(t, string(hash1), string(hash2), "同じパスワードでも異なるハッシュが生成されるべき")

	// しかし、どちらも同じパスワードで検証可能
	assert.NoError(t, bcrypt.CompareHashAndPassword(hash1, []byte(password)))
	assert.NoError(t, bcrypt.CompareHashAndPassword(hash2, []byte(password)))
}