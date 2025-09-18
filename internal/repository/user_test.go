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

func TestUserRepository_Create(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := NewUserRepository(client)
	ctx := context.Background()

	t.Run("正常系: ユーザー作成", func(t *testing.T) {
		email := "test@example.com"
		passwordHash := "hashedpassword"
		name := "Test User"

		user, err := repo.Create(ctx, email, passwordHash, name)

		require.NoError(t, err)
		assert.NotNil(t, user)
		assert.NotZero(t, user.ID)
		assert.NotZero(t, user.CreatedAt)
		assert.NotZero(t, user.UpdatedAt)

		// user_info も作成されているか確認
		userWithInfo, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		assert.NotNil(t, userWithInfo.Edges.Info)
		assert.Equal(t, email, userWithInfo.Edges.Info.Email)
		assert.Equal(t, passwordHash, userWithInfo.Edges.Info.PasswordHash)
		assert.Equal(t, name, userWithInfo.Edges.Info.Name)
	})

	t.Run("異常系: 重複するemail", func(t *testing.T) {
		email := "duplicate@example.com"
		passwordHash := "hashedpassword"
		name := "Test User"

		// 最初のユーザー作成
		_, err := repo.Create(ctx, email, passwordHash, name)
		require.NoError(t, err)

		// 同じemailで再度作成を試行
		_, err = repo.Create(ctx, email, passwordHash, name+"2")
		assert.Error(t, err)
	})
}

func TestUserRepository_GetByID(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := NewUserRepository(client)
	ctx := context.Background()

	t.Run("正常系: ユーザー取得", func(t *testing.T) {
		// テストデータ作成
		email := "getbyid@example.com"
		passwordHash := "hashedpassword"
		name := "GetByID User"

		createdUser, err := repo.Create(ctx, email, passwordHash, name)
		require.NoError(t, err)

		// 取得テスト
		user, err := repo.GetByID(ctx, createdUser.ID)
		require.NoError(t, err)
		assert.Equal(t, createdUser.ID, user.ID)
		assert.NotNil(t, user.Edges.Info)
		assert.Equal(t, email, user.Edges.Info.Email)
		assert.Equal(t, name, user.Edges.Info.Name)
	})

	t.Run("異常系: 存在しないID", func(t *testing.T) {
		_, err := repo.GetByID(ctx, 999999)
		assert.Error(t, err)
	})
}

func TestUserRepository_GetByEmail(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := NewUserRepository(client)
	ctx := context.Background()

	t.Run("正常系: Email でユーザー取得", func(t *testing.T) {
		// テストデータ作成
		email := "getbyemail@example.com"
		passwordHash := "hashedpassword"
		name := "GetByEmail User"

		createdUser, err := repo.Create(ctx, email, passwordHash, name)
		require.NoError(t, err)

		// 取得テスト
		user, err := repo.GetByEmail(ctx, email)
		require.NoError(t, err)
		assert.Equal(t, createdUser.ID, user.ID)
		assert.NotNil(t, user.Edges.Info)
		assert.Equal(t, email, user.Edges.Info.Email)
		assert.Equal(t, name, user.Edges.Info.Name)
	})

	t.Run("異常系: 存在しないEmail", func(t *testing.T) {
		_, err := repo.GetByEmail(ctx, "nonexistent@example.com")
		assert.Error(t, err)
	})
}

func TestUserRepository_Update(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := NewUserRepository(client)
	ctx := context.Background()

	t.Run("正常系: ユーザー名更新", func(t *testing.T) {
		// テストデータ作成
		email := "update@example.com"
		passwordHash := "hashedpassword"
		name := "Original Name"

		createdUser, err := repo.Create(ctx, email, passwordHash, name)
		require.NoError(t, err)

		// 更新テスト
		newName := "Updated Name"
		err = repo.Update(ctx, createdUser.ID, newName)
		require.NoError(t, err)

		// 更新確認
		user, err := repo.GetByID(ctx, createdUser.ID)
		require.NoError(t, err)
		assert.Equal(t, newName, user.Edges.Info.Name)
	})
}

func TestUserRepository_UpdatePassword(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := NewUserRepository(client)
	ctx := context.Background()

	t.Run("正常系: パスワード更新", func(t *testing.T) {
		// テストデータ作成
		email := "updatepass@example.com"
		passwordHash := "originalpassword"
		name := "Update Password User"

		createdUser, err := repo.Create(ctx, email, passwordHash, name)
		require.NoError(t, err)

		// パスワード更新テスト
		newPasswordHash := "newpasswordhash"
		err = repo.UpdatePassword(ctx, createdUser.ID, newPasswordHash)
		require.NoError(t, err)

		// 更新確認
		user, err := repo.GetByID(ctx, createdUser.ID)
		require.NoError(t, err)
		assert.Equal(t, newPasswordHash, user.Edges.Info.PasswordHash)
	})
}

func TestUserRepository_Delete(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := NewUserRepository(client)
	ctx := context.Background()

	t.Run("正常系: ユーザー削除", func(t *testing.T) {
		// テストデータ作成
		email := "delete@example.com"
		passwordHash := "hashedpassword"
		name := "Delete User"

		createdUser, err := repo.Create(ctx, email, passwordHash, name)
		require.NoError(t, err)

		// 削除テスト
		err = repo.Delete(ctx, createdUser.ID)
		require.NoError(t, err)

		// 削除確認
		_, err = repo.GetByID(ctx, createdUser.ID)
		assert.Error(t, err)
	})
}

func TestUserRepository_Exists(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := NewUserRepository(client)
	ctx := context.Background()

	t.Run("正常系: ユーザー存在確認", func(t *testing.T) {
		email := "exists@example.com"
		passwordHash := "hashedpassword"
		name := "Exists User"

		// ユーザー作成前
		exists, err := repo.Exists(ctx, email)
		require.NoError(t, err)
		assert.False(t, exists)

		// ユーザー作成
		_, err = repo.Create(ctx, email, passwordHash, name)
		require.NoError(t, err)

		// ユーザー作成後
		exists, err = repo.Exists(ctx, email)
		require.NoError(t, err)
		assert.True(t, exists)
	})
}

func TestUserRepository_List(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	repo := NewUserRepository(client)
	ctx := context.Background()

	t.Run("正常系: ユーザー一覧取得", func(t *testing.T) {
		// テストデータ作成
		for i := 1; i <= 5; i++ {
			email := fmt.Sprintf("list%d@example.com", i)
			_, err := repo.Create(ctx, email, "password", fmt.Sprintf("User %d", i))
			require.NoError(t, err)
		}

		// 一覧取得テスト
		users, err := repo.List(ctx, 0, 10)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(users), 5)

		// オフセット・リミットテスト
		users, err = repo.List(ctx, 1, 2)
		require.NoError(t, err)
		assert.Len(t, users, 2)
	})
}