#!/bin/bash

# 開発ツールのインストールスクリプト

echo "Installing development tools..."

# Air (ホットリロード)
echo "Installing Air..."
go install github.com/air-verse/air@v1.52.3

# Migrate (マイグレーションツール)
echo "Installing Migrate..."
go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Atlas (スキーママイグレーション)
echo "Installing Atlas..."
go install ariga.io/atlas/cmd/atlas@latest

# Ent (ORM)
echo "Installing Ent..."
go install entgo.io/ent/cmd/ent@latest

echo "All development tools installed successfully!"

# バージョン確認
echo ""
echo "Tool versions:"
air -v
migrate -version
atlas version
ent version