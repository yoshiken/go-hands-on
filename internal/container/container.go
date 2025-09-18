package container

import (
	"fmt"

	"github.com/samber/do/v2"
	"github.com/yoshiken/go-hands-on/ent"
	"github.com/yoshiken/go-hands-on/internal/config"
	"github.com/yoshiken/go-hands-on/internal/handler"
	"github.com/yoshiken/go-hands-on/internal/repository"
	"github.com/yoshiken/go-hands-on/internal/service"
)

// SetupContainer samber/do を使ってDIコンテナを設定
func SetupContainer() *do.RootScope {
	container := do.New()

	// Config プロバイダー
	do.ProvideValue(container, config.Load())

	// Ent Client プロバイダー
	do.Provide[*ent.Client](container, NewEntClient)

	// Repository プロバイダー
	do.Provide[*repository.UserRepository](container, NewUserRepository)
	do.Provide[*repository.LinkRepository](container, NewLinkRepository)

	// Services プロバイダー
	do.Provide[*service.HealthService](container, NewHealthService)
	do.Provide[*service.UserService](container, NewUserService)
	do.Provide[*service.LinkService](container, NewLinkService)

	// Handlers プロバイダー
	do.Provide[*handler.HealthHandler](container, NewHealthHandler)
	do.Provide[*handler.AuthHandler](container, NewAuthHandler)
	do.Provide[*handler.LinkHandler](container, NewLinkHandler)

	return container
}

// NewEntClient Ent Client を作成するファクトリー関数
func NewEntClient(i do.Injector) (*ent.Client, error) {
	cfg, err := do.Invoke[*config.Config](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}
	return cfg.NewEntClient()
}

// NewUserRepository UserRepository を作成するファクトリー関数
func NewUserRepository(i do.Injector) (*repository.UserRepository, error) {
	client, err := do.Invoke[*ent.Client](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get ent client: %w", err)
	}
	return repository.NewUserRepository(client), nil
}

// NewLinkRepository LinkRepository を作成するファクトリー関数
func NewLinkRepository(i do.Injector) (*repository.LinkRepository, error) {
	client, err := do.Invoke[*ent.Client](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get ent client: %w", err)
	}
	return repository.NewLinkRepository(client), nil
}

// NewHealthService HealthService を作成するファクトリー関数
func NewHealthService(i do.Injector) (*service.HealthService, error) {
	client, err := do.Invoke[*ent.Client](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get ent client: %w", err)
	}
	return service.NewHealthService(client), nil
}

// NewUserService UserService を作成するファクトリー関数
func NewUserService(i do.Injector) (*service.UserService, error) {
	userRepo, err := do.Invoke[*repository.UserRepository](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get user repository: %w", err)
	}
	return service.NewUserService(userRepo), nil
}

// NewLinkService LinkService を作成するファクトリー関数
func NewLinkService(i do.Injector) (*service.LinkService, error) {
	linkRepo, err := do.Invoke[*repository.LinkRepository](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get link repository: %w", err)
	}
	return service.NewLinkService(linkRepo), nil
}

// NewHealthHandler HealthHandler を作成するファクトリー関数
func NewHealthHandler(i do.Injector) (*handler.HealthHandler, error) {
	healthService, err := do.Invoke[*service.HealthService](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get health service: %w", err)
	}
	return handler.NewHealthHandler(healthService), nil
}

// NewAuthHandler AuthHandler を作成するファクトリー関数
func NewAuthHandler(i do.Injector) (*handler.AuthHandler, error) {
	userService, err := do.Invoke[*service.UserService](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get user service: %w", err)
	}
	return handler.NewAuthHandler(userService), nil
}

// NewLinkHandler LinkHandler を作成するファクトリー関数
func NewLinkHandler(i do.Injector) (*handler.LinkHandler, error) {
	linkService, err := do.Invoke[*service.LinkService](i)
	if err != nil {
		return nil, fmt.Errorf("failed to get link service: %w", err)
	}
	return handler.NewLinkHandler(linkService), nil
}