package repository

import (
	"context"
	"fmt"

	"github.com/yoshiken/go-hands-on/ent"
	"github.com/yoshiken/go-hands-on/ent/link"
	"github.com/yoshiken/go-hands-on/ent/user"
	"github.com/yoshiken/go-hands-on/ent/userinfo"
)

// UserRepository ユーザーリポジトリ
type UserRepository struct {
	client *ent.Client
}

// NewUserRepository ユーザーリポジトリを作成
func NewUserRepository(client *ent.Client) *UserRepository {
	return &UserRepository{
		client: client,
	}
}

// Create ユーザーを作成（usersとuser_infoの両方）
func (r *UserRepository) Create(ctx context.Context, email, passwordHash, name string) (*ent.User, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}

	defer func() {
		if v := recover(); v != nil {
			tx.Rollback()
			panic(v)
		}
	}()

	// usersテーブルにレコード作成
	u, err := tx.User.
		Create().
		Save(ctx)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// user_infoテーブルにレコード作成
	_, err = tx.UserInfo.
		Create().
		SetUserID(u.ID).
		SetEmail(email).
		SetPasswordHash(passwordHash).
		SetName(name).
		Save(ctx)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create user info: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return u, nil
}

// GetByID IDでユーザーを取得（user_infoも含む）
func (r *UserRepository) GetByID(ctx context.Context, id int) (*ent.User, error) {
	u, err := r.client.User.
		Query().
		Where(user.ID(id)).
		WithInfo().
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return u, nil
}

// GetByEmail Emailでユーザーを取得
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*ent.User, error) {
	u, err := r.client.User.
		Query().
		Where(user.HasInfoWith(userinfo.Email(email))).
		WithInfo().
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return u, nil
}

// Update ユーザー情報を更新
func (r *UserRepository) Update(ctx context.Context, id int, name string) error {
	_, err := r.client.UserInfo.
		Update().
		Where(userinfo.UserID(id)).
		SetName(name).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("failed to update user info: %w", err)
	}

	return nil
}

// UpdatePassword パスワードハッシュを更新
func (r *UserRepository) UpdatePassword(ctx context.Context, id int, passwordHash string) error {
	_, err := r.client.UserInfo.
		Update().
		Where(userinfo.UserID(id)).
		SetPasswordHash(passwordHash).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// Delete ユーザーを削除（user_infoとリンクも削除）
func (r *UserRepository) Delete(ctx context.Context, id int) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}

	defer func() {
		if v := recover(); v != nil {
			tx.Rollback()
			panic(v)
		}
	}()

	// まずリンクを削除
	_, err = tx.Link.Delete().Where(link.UserID(id)).Exec(ctx)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete user links: %w", err)
	}

	// user_infoを削除
	_, err = tx.UserInfo.Delete().Where(userinfo.UserID(id)).Exec(ctx)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete user info: %w", err)
	}

	// usersを削除
	err = tx.User.DeleteOneID(id).Exec(ctx)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// List ユーザー一覧を取得
func (r *UserRepository) List(ctx context.Context, offset, limit int) ([]*ent.User, error) {
	users, err := r.client.User.
		Query().
		WithInfo().
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, nil
}

// Exists ユーザーが存在するかチェック
func (r *UserRepository) Exists(ctx context.Context, email string) (bool, error) {
	exists, err := r.client.UserInfo.
		Query().
		Where(userinfo.Email(email)).
		Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}

	return exists, nil
}