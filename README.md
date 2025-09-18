# Go Hands-on Project - 社内リンク共有API

Go言語学習用のハンズオンプロジェクトです。リンク共有APIを実装することで、Go/Gin/Ent/MySQLを使ったWeb API開発を学習できます。

## 🚀 クイックスタート

### 1. 初期セットアップ（Docker完結）
```bash
# Docker環境セットアップスクリプトを実行
# ホスト環境は汚染されません
./scripts/setup.sh
```

### 2. 開発環境の起動
```bash
# 方法A: Dev Container（推奨）
code .  # VS Codeで開き、Dev Containerで再度開く

# 方法B: Docker Compose
docker-compose up -d
```

### 3. 実装開始
詳細な実装手順は **[IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md)** を参照してください。

### 4. API仕様書の生成（オプション）
```bash
# RedoclyでHTML版API仕様書を生成
./scripts/generate-docs.sh

# 生成されたHTMLファイルをブラウザで開く
# ./api-doc/api-docs.html
```

## 📚 ドキュメント

- **[📋 IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md)** - 段階的な実装手順
- **[🔧 TROUBLESHOOTING.md](./docs/TROUBLESHOOTING.md)** - よくある問題と解決方法
- **[📊 requirements.md](./requirements.md)** - プロジェクト要件
- **[🏗️ folder-structure.md](./docs/folder-structure.md)** - フォルダ構成説明
- **[📮 POSTMAN_GUIDE.md](./api-doc/POSTMAN_GUIDE.md)** - Postman APIテストガイド
- **[📄 api-spec.yml](./api-doc/api-spec.yml)** - OpenAPI 3.0 仕様書（HTML生成: `./scripts/generate-docs.sh`）

## 🎯 学習目標

- Go言語での Web API 開発
- Gin フレームワークの使い方
- Ent ORM を使ったデータベース操作
- 依存性注入（DI）の実装
- テスト駆動開発（TDD）の実践
- Docker を使った開発環境構築

---

# 開発環境（参考）

以下は開発環境の起動方法です。実装開始前の参考として活用してください。

## 開発環境起動

### Dev Container使用（推奨）
```bash
# VS Codeで.devcontainerを開く
# または
code .devcontainer
```

### Docker Compose使用
```bash
# 開発サーバー起動（MySQL + Gin、ホットリロード付き）
docker-compose -f docker-compose.dev.yml up -d

# ログ確認
docker-compose -f docker-compose.dev.yml logs -f

# MySQLのみ起動確認
docker-compose -f docker-compose.dev.yml logs mysql

# 停止
docker-compose -f docker-compose.dev.yml down

# データも削除する場合
docker-compose -f docker-compose.dev.yml down -v
```

### ローカル開発
```bash
# 依存関係インストール
go mod download

# 開発ツールインストール
./scripts/install-tools.sh
# または個別に:
# go install github.com/air-verse/air@v1.61.1
# go install ariga.io/atlas/cmd/atlas@latest
# go install entgo.io/ent/cmd/ent@latest

# ホットリロード開始
air

# または通常実行
go run main.go
```

## 動作確認

```bash
# Hello World API
curl http://localhost:8080
# {"message":"Hello World!"}

# 基本ヘルスチェック
curl http://localhost:8080/health
# {"status":"ok","timestamp":"2023-12-18T10:00:00Z"}

# Readinessチェック（MySQL接続確認）
curl http://localhost:8080/health/ready
# {"status":"ok","timestamp":"2023-12-18T10:00:00Z","checks":{"database":{"status":"ok","response_time":"2ms","message":"MySQL connection successful"}},"uptime":"1h23m45s"}

# MySQL直接接続確認
docker exec -it go-hands-on-mysql mysql -u root -ppassword -e "SHOW DATABASES;"

# API仕様書をHTML生成（オプション）
./scripts/generate-docs.sh
# api-doc/api-docs.html が生成される
```

## データベース操作

```bash
# マイグレーション実行
./scripts/migrate.sh

# Entコード生成
./scripts/generate.sh

# MySQL接続
mysql -h localhost -P 3306 -u root -ppassword go_hands_on
```

## テスト実行

### 全てのテスト実行
```bash
# Docker コンテナ内で全テスト実行
docker exec go-hands-on-dev go test -v ./...

# ローカル環境（Go がインストール済み）
go test -v ./...
```

### テスト種別ごとの実行
```bash
# 単体テストのみ
go test -v ./internal/...

# 統合テストのみ
go test -v ./tests/integration/...

# テスト時間短縮（統合テストをスキップ）
go test -short -v ./...
```

### テストカバレッジ
```bash
# カバレッジ付きテスト実行
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# 関数別カバレッジ表示
go tool cover -func=coverage.out
```

### Makefileコマンド（開発環境のみ）
```bash
# ヘルプ表示
make help

# テスト関連
make test              # 全テスト実行
make test-unit         # 単体テストのみ
make test-integration  # 統合テストのみ
make test-coverage     # カバレッジ付き実行
make health            # ヘルスチェックエンドポイント確認

# 開発環境管理
make dev              # 開発環境起動
make dev-stop         # 開発環境停止
make dev-logs         # ログ表示
```

## 構成
- **Language**: Go 1.24
- **Framework**: Gin
- **Database**: MySQL 8.0
- **ORM**: Ent
- **Migration**: Atlas
- **DI Container**: samber/do v2
- **Architecture**: Layered + DI Pattern
- **Hot Reload**: Air v1.61.1
- **Testing**: testify, sqlmock
- **Development**: Dev Container + Docker Compose

## アーキテクチャ

### レイヤー構成
```
main.go → app → container (DI) → router → handler → service → repository → ent/mysql
```

### 主要パッケージ
- **main.go**: エントリーポイント（最小限）
- **internal/app**: アプリケーション初期化・graceful shutdown
- **internal/container**: samber/do による依存関係管理
- **internal/handler**: HTTPリクエスト/レスポンス処理
- **internal/service**: ビジネスロジック実装
- **internal/config**: 設定管理・DB接続

詳細は [docs/architecture.md](./docs/architecture.md) を参照