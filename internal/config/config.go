package config

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/yoshiken/go-hands-on/ent"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
)

// Config アプリケーション設定
type Config struct {
	Port       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	GinMode    string
}

// Load 環境変数から設定を読み込み
func Load() *Config {
	config := &Config{
		Port:       getEnv("PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "go_hands_on"),
		JWTSecret:  getRequiredEnv("JWT_SECRET"),
		GinMode:    getEnv("GIN_MODE", "debug"),
	}
	return config
}

// DSN データベース接続文字列を生成
func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

// NewDB データベース接続を作成
func (c *Config) NewDB() (*sql.DB, error) {
	return c.NewDBWithContext(context.Background())
}

// NewDBWithContext コンテキスト付きでデータベース接続を作成
func (c *Config) NewDBWithContext(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("mysql", c.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 接続プール設定
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// タイムアウト付きで接続確認
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("Database connected successfully to %s:%s/%s", c.DBHost, c.DBPort, c.DBName)
	return db, nil
}

// NewEntClient Ent Client を作成
func (c *Config) NewEntClient() (*ent.Client, error) {
	return c.NewEntClientWithContext(context.Background())
}

// NewEntClientWithContext コンテキスト付きでEnt Client を作成
func (c *Config) NewEntClientWithContext(ctx context.Context) (*ent.Client, error) {
	// MySQL接続を作成
	db, err := c.NewDBWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create database connection: %w", err)
	}

	// Entクライアントを作成
	drv := entsql.OpenDB(dialect.MySQL, db)
	client := ent.NewClient(ent.Driver(drv))

	log.Printf("Ent client created successfully")
	return client, nil
}

// getEnv 環境変数取得（デフォルト値付き）
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getRequiredEnv 必須環境変数取得（デフォルト値なし）
func getRequiredEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Required environment variable %s is not set", key)
	}
	return value
}