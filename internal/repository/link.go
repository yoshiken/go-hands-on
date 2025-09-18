package repository

import (
	"context"
	"fmt"

	"github.com/yoshiken/go-hands-on/ent"
	"github.com/yoshiken/go-hands-on/ent/link"
)

// LinkRepository リンクリポジトリ
type LinkRepository struct {
	client *ent.Client
}

// NewLinkRepository リンクリポジトリを作成
func NewLinkRepository(client *ent.Client) *LinkRepository {
	return &LinkRepository{
		client: client,
	}
}

// Create リンクを作成
func (r *LinkRepository) Create(ctx context.Context, userID int, url, title string, description, category *string) (*ent.Link, error) {
	builder := r.client.Link.
		Create().
		SetUserID(userID).
		SetURL(url).
		SetTitle(title)

	if description != nil {
		builder = builder.SetDescription(*description)
	}
	if category != nil {
		builder = builder.SetCategory(*category)
	}

	l, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create link: %w", err)
	}

	return l, nil
}

// GetByID IDでリンクを取得
func (r *LinkRepository) GetByID(ctx context.Context, id int) (*ent.Link, error) {
	l, err := r.client.Link.
		Query().
		Where(link.ID(id)).
		WithUser().
		WithLinkTags(func(q *ent.LinkTagQuery) {
			q.WithTag()
		}).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get link by id: %w", err)
	}

	return l, nil
}

// GetByUserID ユーザーIDでリンク一覧を取得
func (r *LinkRepository) GetByUserID(ctx context.Context, userID int, offset, limit int) ([]*ent.Link, error) {
	links, err := r.client.Link.
		Query().
		Where(link.UserID(userID)).
		WithLinkTags(func(q *ent.LinkTagQuery) {
			q.WithTag()
		}).
		Order(ent.Desc(link.FieldCreatedAt)).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get links by user id: %w", err)
	}

	return links, nil
}

// GetByCategory カテゴリでリンク一覧を取得
func (r *LinkRepository) GetByCategory(ctx context.Context, category string, offset, limit int) ([]*ent.Link, error) {
	links, err := r.client.Link.
		Query().
		Where(link.Category(category)).
		WithUser().
		WithLinkTags(func(q *ent.LinkTagQuery) {
			q.WithTag()
		}).
		Order(ent.Desc(link.FieldCreatedAt)).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get links by category: %w", err)
	}

	return links, nil
}

// Search キーワードでリンクを検索（タイトル、説明、URLを対象）
func (r *LinkRepository) Search(ctx context.Context, keyword string, offset, limit int) ([]*ent.Link, error) {
	links, err := r.client.Link.
		Query().
		Where(
			link.Or(
				link.TitleContains(keyword),
				link.DescriptionContains(keyword),
				link.URLContains(keyword),
			),
		).
		WithUser().
		WithLinkTags(func(q *ent.LinkTagQuery) {
			q.WithTag()
		}).
		Order(ent.Desc(link.FieldCreatedAt)).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to search links: %w", err)
	}

	return links, nil
}

// Update リンクを更新
func (r *LinkRepository) Update(ctx context.Context, id int, title string, description, category *string) (*ent.Link, error) {
	builder := r.client.Link.
		UpdateOneID(id).
		SetTitle(title)

	if description != nil {
		builder = builder.SetDescription(*description)
	} else {
		builder = builder.ClearDescription()
	}

	if category != nil {
		builder = builder.SetCategory(*category)
	} else {
		builder = builder.ClearCategory()
	}

	l, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update link: %w", err)
	}

	return l, nil
}

// Delete リンクを削除
func (r *LinkRepository) Delete(ctx context.Context, id int) error {
	err := r.client.Link.
		DeleteOneID(id).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete link: %w", err)
	}

	return nil
}

// List すべてのリンクを取得
func (r *LinkRepository) List(ctx context.Context, offset, limit int) ([]*ent.Link, error) {
	links, err := r.client.Link.
		Query().
		WithUser().
		WithLinkTags(func(q *ent.LinkTagQuery) {
			q.WithTag()
		}).
		Order(ent.Desc(link.FieldCreatedAt)).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list links: %w", err)
	}

	return links, nil
}

// CountByUserID ユーザーのリンク数を取得
func (r *LinkRepository) CountByUserID(ctx context.Context, userID int) (int, error) {
	count, err := r.client.Link.
		Query().
		Where(link.UserID(userID)).
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count links by user id: %w", err)
	}

	return count, nil
}

// IsOwner リンクの所有者かチェック
func (r *LinkRepository) IsOwner(ctx context.Context, linkID, userID int) (bool, error) {
	exists, err := r.client.Link.
		Query().
		Where(
			link.ID(linkID),
			link.UserID(userID),
		).
		Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to check link ownership: %w", err)
	}

	return exists, nil
}