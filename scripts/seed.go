package main

import (
	"context"
	"log"

	"github.com/yoshiken/go-hands-on/internal/config"
	"github.com/yoshiken/go-hands-on/ent/link"
	"github.com/yoshiken/go-hands-on/ent/linktag"
	"github.com/yoshiken/go-hands-on/ent/tag"
	"github.com/yoshiken/go-hands-on/ent/userinfo"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Create Ent client
	client, err := cfg.NewEntClient()
	if err != nil {
		log.Fatalf("failed to create ent client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	log.Println("🌱 Starting seed data creation...")

	// Create test users
	users := []struct {
		email    string
		password string
		name     string
	}{
		{"alice@example.com", "password123", "Alice Johnson"},
		{"bob@example.com", "password123", "Bob Smith"},
		{"charlie@example.com", "password123", "Charlie Brown"},
	}

	userIDs := make([]int, len(users))

	for i, u := range users {
		// Check if user already exists
		exists, err := client.UserInfo.Query().Where(userinfo.Email(u.email)).Exist(ctx)
		if err != nil {
			log.Fatalf("failed to check user existence: %v", err)
		}

		if exists {
			log.Printf("⚠️  User %s already exists, skipping...", u.email)
			// Get existing user ID
			userInfo, err := client.UserInfo.Query().Where(userinfo.Email(u.email)).WithUser().Only(ctx)
			if err != nil {
				log.Fatalf("failed to get existing user: %v", err)
			}
			userIDs[i] = userInfo.Edges.User.ID
			continue
		}

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("failed to hash password: %v", err)
		}

		// Start transaction
		tx, err := client.Tx(ctx)
		if err != nil {
			log.Fatalf("failed to start transaction: %v", err)
		}

		// Create user
		user, err := tx.User.Create().Save(ctx)
		if err != nil {
			tx.Rollback()
			log.Fatalf("failed to create user: %v", err)
		}

		// Create user info
		_, err = tx.UserInfo.Create().
			SetUserID(user.ID).
			SetEmail(u.email).
			SetPasswordHash(string(hashedPassword)).
			SetName(u.name).
			Save(ctx)
		if err != nil {
			tx.Rollback()
			log.Fatalf("failed to create user info: %v", err)
		}

		// Commit transaction
		if err := tx.Commit(); err != nil {
			log.Fatalf("failed to commit transaction: %v", err)
		}

		userIDs[i] = user.ID
		log.Printf("✅ Created user: %s (ID: %d)", u.name, user.ID)
	}

	// Create test links
	links := []struct {
		userIndex   int
		url         string
		title       string
		description string
		category    string
	}{
		{0, "https://golang.org", "Go Programming Language", "Official Go website", "programming"},
		{0, "https://gin-gonic.com", "Gin Web Framework", "HTTP web framework written in Go", "programming"},
		{1, "https://entgo.io", "Ent ORM", "Simple, yet powerful ORM for Go", "programming"},
		{1, "https://github.com", "GitHub", "Where the world builds software", "tools"},
		{2, "https://docker.com", "Docker", "Containerization platform", "tools"},
		{2, "https://kubernetes.io", "Kubernetes", "Container orchestration platform", "tools"},
		{0, "https://qiita.com", "Qiita", "プログラマーの知識共有プラットフォーム", "programming"},
		{1, "https://zenn.dev", "Zenn", "エンジニアのための技術情報共有サイト", "programming"},
	}

	for _, l := range links {
		// Check if link already exists
		exists, err := client.Link.Query().Where(link.URL(l.url)).Exist(ctx)
		if err != nil {
			log.Fatalf("failed to check link existence: %v", err)
		}

		if exists {
			log.Printf("⚠️  Link %s already exists, skipping...", l.title)
			continue
		}

		// Create link
		link, err := client.Link.Create().
			SetUserID(userIDs[l.userIndex]).
			SetURL(l.url).
			SetTitle(l.title).
			SetDescription(l.description).
			SetCategory(l.category).
			Save(ctx)
		if err != nil {
			log.Fatalf("failed to create link: %v", err)
		}

		log.Printf("✅ Created link: %s (ID: %d)", l.title, link.ID)
	}

	// Create test tags
	tags := []string{"Go", "Web Development", "Backend", "API", "Database", "Docker", "学習", "技術記事"}

	tagIDs := make(map[string]int)

	for _, tagName := range tags {
		// Check if tag already exists
		existingTag, err := client.Tag.Query().Where(tag.Name(tagName)).Only(ctx)
		if err == nil {
			tagIDs[tagName] = existingTag.ID
			log.Printf("⚠️  Tag %s already exists, skipping...", tagName)
			continue
		}

		// Create tag
		tag, err := client.Tag.Create().
			SetName(tagName).
			Save(ctx)
		if err != nil {
			log.Fatalf("failed to create tag: %v", err)
		}

		tagIDs[tagName] = tag.ID
		log.Printf("✅ Created tag: %s (ID: %d)", tagName, tag.ID)
	}

	// Create some link-tag relationships
	linkTags := []struct {
		linkTitle string
		tagName   string
	}{
		{"Go Programming Language", "Go"},
		{"Go Programming Language", "Backend"},
		{"Gin Web Framework", "Go"},
		{"Gin Web Framework", "Web Development"},
		{"Gin Web Framework", "API"},
		{"Ent ORM", "Go"},
		{"Ent ORM", "Database"},
		{"Docker", "Docker"},
		{"Qiita", "学習"},
		{"Qiita", "技術記事"},
		{"Zenn", "学習"},
		{"Zenn", "技術記事"},
	}

	for _, lt := range linkTags {
		// Find link by title
		linkEntity, err := client.Link.Query().Where(link.Title(lt.linkTitle)).Only(ctx)
		if err != nil {
			log.Printf("⚠️  Link %s not found, skipping tag association...", lt.linkTitle)
			continue
		}

		tagID, exists := tagIDs[lt.tagName]
		if !exists {
			log.Printf("⚠️  Tag %s not found, skipping association...", lt.tagName)
			continue
		}

		// Check if association already exists
		exists, err = client.LinkTag.Query().Where(
			linktag.And(
				linktag.LinkID(linkEntity.ID),
				linktag.TagID(tagID),
			),
		).Exist(ctx)
		if err != nil {
			log.Fatalf("failed to check link-tag association: %v", err)
		}

		if exists {
			log.Printf("⚠️  Link-Tag association already exists: %s - %s", lt.linkTitle, lt.tagName)
			continue
		}

		// Create link-tag association
		_, err = client.LinkTag.Create().
			SetLinkID(linkEntity.ID).
			SetTagID(tagID).
			Save(ctx)
		if err != nil {
			log.Fatalf("failed to create link-tag association: %v", err)
		}

		log.Printf("✅ Associated link %s with tag %s", lt.linkTitle, lt.tagName)
	}

	log.Println("🎉 Seed data creation completed successfully!")
	log.Println("📊 Summary:")
	log.Printf("   - Users: %d", len(users))
	log.Printf("   - Links: %d", len(links))
	log.Printf("   - Tags: %d", len(tags))
	log.Printf("   - Link-Tag associations: %d", len(linkTags))
}