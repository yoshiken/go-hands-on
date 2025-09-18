#!/bin/bash

# Go Hands-on Project セットアップスクリプト (Docker版)
set -e

echo "🚀 Go Hands-on Project セットアップを開始します..."
echo "   Docker環境で実行されます（ホスト環境は汚染されません）"

# 現在のディレクトリをプロジェクトルートに設定
cd "$(dirname "$0")/.."

# Docker Compose が利用可能かチェック
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose が見つかりません"
    echo "   Docker Desktop をインストールしてください: https://www.docker.com/products/docker-desktop"
    exit 1
fi

# 環境変数ファイルの設定
if [ ! -f ".env" ]; then
    echo "⚙️  環境変数ファイルを設定中..."
    cp .env.example .env
    echo "✅ .env ファイルが作成されました"
    echo "   必要に応じて .env の値を編集してください"
else
    echo "⚠️  .env ファイルは既に存在します"
fi

# Ent スキーマファイルの生成
echo "🗂️  Ent スキーマディレクトリを準備中..."
if [ ! -d "ent/schema" ]; then
    mkdir -p ent/schema
    echo "✅ ent/schema ディレクトリを作成しました"
else
    echo "⚠️  ent/schema ディレクトリは既に存在します"
fi

# MySQL コンテナを起動
echo "🗄️  MySQL データベースを起動中..."
docker-compose up -d mysql

echo "⏳ MySQL の起動を待機中..."
sleep 5

# Docker内でGo環境をセットアップ
echo "📦 Docker内で依存関係をセットアップ中..."
docker-compose run --rm dev bash -c "
    echo '📋 Go バージョン確認:'
    go version

    echo '📦 依存関係インストール中:'
    go mod tidy

    echo '🔧 開発ツールインストール中:'
    go install github.com/cosmtrek/air@latest
    go install ariga.io/atlas/cmd/atlas@latest
    go install entgo.io/ent/cmd/ent@latest

    echo '✅ Docker内セットアップ完了'
"

echo ""
echo "🎉 セットアップが完了しました！"
echo ""
echo "次のステップ："
echo "1. 📋 IMPLEMENTATION_GUIDE.md を確認してください"
echo "2. 🏗️  Ent スキーマを実装してください (ent/schema/*.go)"
echo "3. ⚡ 開発を開始してください:"
echo ""
echo "   # Docker内で開発環境を起動"
echo "   docker-compose up -d"
echo ""
echo "   # または Dev Container を使用（VS Code推奨）"
echo "   code ."
echo ""
echo "📚 詳細な実装手順は IMPLEMENTATION_GUIDE.md を参照してください。"