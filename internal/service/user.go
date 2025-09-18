package service

import (
	"context"
	"fmt"

	"github.com/yoshiken/go-hands-on/ent"
	"github.com/yoshiken/go-hands-on/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// UserService ユーザーサービス
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService ユーザーサービスを作成
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

// Create ユーザーを作成
func (s *UserService) Create(ctx context.Context, email, password, name string) (*ent.User, error) {
	// パスワードをハッシュ化
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// ユーザー作成
	user, err := s.repo.Create(ctx, email, string(hashedPassword), name)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// 作成されたユーザーの詳細情報を取得（user_infoも含む）
	userWithInfo, err := s.repo.GetByID(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created user: %w", err)
	}

	return userWithInfo, nil
}

// GetByID IDでユーザーを取得
func (s *UserService) GetByID(ctx context.Context, id int) (*ent.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return user, nil
}

// GetByEmail Emailでユーザーを取得
func (s *UserService) GetByEmail(ctx context.Context, email string) (*ent.User, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return user, nil
}

// Authenticate ユーザー認証
func (s *UserService) Authenticate(ctx context.Context, email, password string) (*ent.User, error) {
	// ユーザーを取得
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// パスワードを検証
	if user.Edges.Info == nil {
		return nil, fmt.Errorf("user info not found")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Edges.Info.PasswordHash), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("invalid password: %w", err)
	}

	return user, nil
}

// Update ユーザー情報を更新
func (s *UserService) Update(ctx context.Context, id int, name string) error {
	err := s.repo.Update(ctx, id, name)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

// UpdatePassword パスワードを更新
func (s *UserService) UpdatePassword(ctx context.Context, id int, oldPassword, newPassword string) error {
	// ユーザーを取得
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	if user.Edges.Info == nil {
		return fmt.Errorf("user info not found")
	}

	// 現在のパスワードを検証
	err = bcrypt.CompareHashAndPassword([]byte(user.Edges.Info.PasswordHash), []byte(oldPassword))
	if err != nil {
		return fmt.Errorf("invalid current password: %w", err)
	}

	// 新しいパスワードをハッシュ化
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// パスワードを更新
	err = s.repo.UpdatePassword(ctx, id, string(hashedPassword))
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// Delete ユーザーを削除
func (s *UserService) Delete(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// List ユーザー一覧を取得
func (s *UserService) List(ctx context.Context, offset, limit int) ([]*ent.User, error) {
	users, err := s.repo.List(ctx, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, nil
}

// Exists ユーザーが存在するかチェック
func (s *UserService) Exists(ctx context.Context, email string) (bool, error) {
	exists, err := s.repo.Exists(ctx, email)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}

	return exists, nil
}