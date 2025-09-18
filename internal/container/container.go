package container

import (
	"database/sql"
	"fmt"

	"github.com/samber/do/v2"
	"github.com/yoshiken/go-hands-on/internal/config"
	"github.com/yoshiken/go-hands-on/internal/handler"
	"github.com/yoshiken/go-hands-on/internal/service"
)

// SetupContainer samber/do を使ってDIコンテナを設定
func SetupContainer() *do.RootScope {
	container := do.New()

	// Config プロバイダー
	do.ProvideValue(container, config.Load())

	// Database プロバイダー
	do.Provide[*sql.DB](container, NewDatabase)

	// Services プロバイダー
	do.Provide[*service.HealthService](container, NewHealthService)

	// Handlers プロバイダー
	do.Provide[*handler.HealthHandler](container, NewHealthHandler)

	// 将来的に他のサービス・ハンドラーもここに追加
	// do.Provide[*service.AuthService](container, NewAuthService)
	// do.Provide[*service.LinkService](container, NewLinkService)
	// do.Provide[*handler.AuthHandler](container, NewAuthHandler)
	// do.Provide[*handler.LinkHandler](container, NewLinkHandler)

	return container
}

// NewDatabase データベース接続を作成するファクトリー関数
func NewDatabase(i do.Injector) (*sql.DB, error) {
	cfg, err := do.Invoke[*config.Config](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}
	return cfg.NewDB()
}

// NewHealthService HealthService を作成するファクトリー関数
func NewHealthService(i do.Injector) (*service.HealthService, error) {
	db, err := do.Invoke[*sql.DB](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get database: %w", err)
	}
	return service.NewHealthService(db), nil
}

// NewHealthHandler HealthHandler を作成するファクトリー関数
func NewHealthHandler(i do.Injector) (*handler.HealthHandler, error) {
	healthService, err := do.Invoke[*service.HealthService](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get health service: %w", err)
	}
	return handler.NewHealthHandler(healthService), nil
}

// 将来的に他のファクトリー関数もここに追加
//
// func NewAuthService(s do.Scope) (*service.AuthService, error) {
// 	db := do.MustInvoke[*sql.DB](s)
// 	return service.NewAuthService(db), nil
// }
//
// func NewLinkService(s do.Scope) (*service.LinkService, error) {
// 	db := do.MustInvoke[*sql.DB](s)
// 	authService := do.MustInvoke[*service.AuthService](s)
// 	return service.NewLinkService(db, authService), nil
// }
//
// func NewAuthHandler(s do.Scope) (*handler.AuthHandler, error) {
// 	authService := do.MustInvoke[*service.AuthService](s)
// 	return handler.NewAuthHandler(authService), nil
// }
//
// func NewLinkHandler(s do.Scope) (*handler.LinkHandler, error) {
// 	linkService := do.MustInvoke[*service.LinkService](s)
// 	authService := do.MustInvoke[*service.AuthService](s)
// 	return handler.NewLinkHandler(linkService, authService), nil
// }