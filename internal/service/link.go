package service

import (
	"context"
	"fmt"

	"github.com/yoshiken/go-hands-on/ent"
	"github.com/yoshiken/go-hands-on/internal/repository"
)

// LinkService リンクサービス
type LinkService struct {
	repo *repository.LinkRepository
}

// NewLinkService リンクサービスを作成
func NewLinkService(repo *repository.LinkRepository) *LinkService {
	return &LinkService{
		repo: repo,
	}
}

// Create リンクを作成
func (s *LinkService) Create(ctx context.Context, userID int, url, title string, description, category *string) (*ent.Link, error) {
	link, err := s.repo.Create(ctx, userID, url, title, description, category)
	if err != nil {
		return nil, fmt.Errorf("failed to create link: %w", err)
	}

	return link, nil
}

// GetByID IDでリンクを取得
func (s *LinkService) GetByID(ctx context.Context, id int) (*ent.Link, error) {
	link, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get link by id: %w", err)
	}

	return link, nil
}

// GetByUserID ユーザーIDでリンク一覧を取得
func (s *LinkService) GetByUserID(ctx context.Context, userID int, offset, limit int) ([]*ent.Link, error) {
	links, err := s.repo.GetByUserID(ctx, userID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get links by user id: %w", err)
	}

	return links, nil
}

// GetByCategory カテゴリでリンク一覧を取得
func (s *LinkService) GetByCategory(ctx context.Context, category string, offset, limit int) ([]*ent.Link, error) {
	links, err := s.repo.GetByCategory(ctx, category, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get links by category: %w", err)
	}

	return links, nil
}

// Search キーワードでリンクを検索
func (s *LinkService) Search(ctx context.Context, keyword string, offset, limit int) ([]*ent.Link, error) {
	links, err := s.repo.Search(ctx, keyword, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search links: %w", err)
	}

	return links, nil
}

// Update リンクを更新
func (s *LinkService) Update(ctx context.Context, id int, title string, description, category *string) (*ent.Link, error) {
	link, err := s.repo.Update(ctx, id, title, description, category)
	if err != nil {
		return nil, fmt.Errorf("failed to update link: %w", err)
	}

	return link, nil
}

// Delete リンクを削除
func (s *LinkService) Delete(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete link: %w", err)
	}

	return nil
}

// List すべてのリンクを取得
func (s *LinkService) List(ctx context.Context, offset, limit int) ([]*ent.Link, error) {
	links, err := s.repo.List(ctx, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list links: %w", err)
	}

	return links, nil
}

// CountByUserID ユーザーのリンク数を取得
func (s *LinkService) CountByUserID(ctx context.Context, userID int) (int, error) {
	count, err := s.repo.CountByUserID(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to count links by user id: %w", err)
	}

	return count, nil
}

// IsOwner リンクの所有者かチェック
func (s *LinkService) IsOwner(ctx context.Context, linkID, userID int) (bool, error) {
	isOwner, err := s.repo.IsOwner(ctx, linkID, userID)
	if err != nil {
		return false, fmt.Errorf("failed to check link ownership: %w", err)
	}

	return isOwner, nil
}

// ValidateOwnership リンクの所有権を検証（エラーを返すバージョン）
func (s *LinkService) ValidateOwnership(ctx context.Context, linkID, userID int) error {
	isOwner, err := s.IsOwner(ctx, linkID, userID)
	if err != nil {
		return fmt.Errorf("failed to validate ownership: %w", err)
	}

	if !isOwner {
		return fmt.Errorf("user %d is not the owner of link %d", userID, linkID)
	}

	return nil
}