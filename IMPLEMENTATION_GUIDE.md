# 実装ガイド - Go Hands-on Project

このドキュメントは、Go Hands-on Project の実装手順を段階的に説明します。

## 🎯 学習目標

- Go言語での Web API 開発
- Gin フレームワークの使い方
- Ent ORM を使ったデータベース操作
- 依存性注入（DI）の実装
- テスト駆動開発（TDD）の実践
- Docker を使った開発環境構築

## 📋 前提条件

- Go 1.24 以上
- Docker & Docker Compose
- 基本的な Go 言語の知識

## 🚀 セットアップ

### 1. 初期セットアップ（Docker環境）

```bash
# Docker版セットアップスクリプトの実行
# ホスト環境を汚染せずにすべてDocker内で完結
./scripts/setup.sh
```

このスクリプトが自動で以下を実行します：
- `.env` ファイルの作成
- MySQL コンテナの起動
- Docker内でのGo依存関係とツールのインストール

### 2. 開発環境の選択

以下のいずれかの方法で開発を進めてください：

#### 方法A: Dev Container（推奨）
```bash
# VS Code で開く
code .
# 「Dev Container で再度開く」を選択
```

#### 方法B: Docker Compose
```bash
# 開発環境を起動
docker-compose up -d

# 開発コンテナ内でコマンド実行
docker-compose exec dev bash
```

## 📝 実装手順

### Step 1: Ent スキーマの定義

`ent/schema/` ディレクトリに以下のスキーマファイルを実装してください：

#### 1.1 User スキーマ (`ent/schema/user.go`)

```go
package schema

import (
    "time"
    "entgo.io/ent"
    "entgo.io/ent/schema/edge"
    "entgo.io/ent/schema/field"
)

type User struct {
    ent.Schema
}

func (User) Fields() []ent.Field {
    return []ent.Field{
        field.Int("id").StorageKey("id"),
        field.Time("created_at").Default(time.Now).Immutable(),
        field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
    }
}

func (User) Edges() []ent.Edge {
    return []ent.Edge{
        edge.To("info", UserInfo.Type).Unique(),
        edge.To("links", Link.Type),
    }
}
```

#### 1.2 UserInfo スキーマ (`ent/schema/userinfo.go`)

```go
package schema

import (
    "time"
    "entgo.io/ent"
    "entgo.io/ent/schema/edge"
    "entgo.io/ent/schema/field"
)

type UserInfo struct {
    ent.Schema
}

func (UserInfo) Fields() []ent.Field {
    return []ent.Field{
        field.Int("user_id").StorageKey("user_id").Unique(),
        field.String("email").MaxLen(255).Unique(),
        field.String("password_hash").MaxLen(255).Sensitive(),
        field.String("name").MaxLen(100),
        field.Time("created_at").Default(time.Now).Immutable(),
        field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
    }
}

func (UserInfo) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("user", User.Type).Ref("info").Field("user_id").Unique().Required(),
    }
}
```

#### 1.3 Link スキーマ (`ent/schema/link.go`)

```go
package schema

import (
    "time"
    "entgo.io/ent"
    "entgo.io/ent/schema/edge"
    "entgo.io/ent/schema/field"
)

type Link struct {
    ent.Schema
}

func (Link) Fields() []ent.Field {
    return []ent.Field{
        field.Int("id").StorageKey("id"),
        field.Int("user_id").StorageKey("user_id"),
        field.String("url").MaxLen(2048),
        field.String("title").MaxLen(200),
        field.String("description").MaxLen(1000).Optional(),
        field.String("category").MaxLen(50).Optional(),
        field.Time("created_at").Default(time.Now).Immutable(),
        field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
    }
}

func (Link) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("user", User.Type).Ref("links").Field("user_id").Unique().Required(),
        edge.To("link_tags", LinkTag.Type),
    }
}
```

#### 1.4 Tag スキーマ (`ent/schema/tag.go`)

```go
package schema

import (
    "entgo.io/ent"
    "entgo.io/ent/schema/edge"
    "entgo.io/ent/schema/field"
)

type Tag struct {
    ent.Schema
}

func (Tag) Fields() []ent.Field {
    return []ent.Field{
        field.Int("id").StorageKey("id"),
        field.String("name").MaxLen(50).Unique(),
    }
}

func (Tag) Edges() []ent.Edge {
    return []ent.Edge{
        edge.To("link_tags", LinkTag.Type),
    }
}
```

#### 1.5 LinkTag スキーマ (`ent/schema/linktag.go`)

```go
package schema

import (
    "entgo.io/ent"
    "entgo.io/ent/schema/edge"
    "entgo.io/ent/schema/field"
)

type LinkTag struct {
    ent.Schema
}

func (LinkTag) Fields() []ent.Field {
    return []ent.Field{
        field.Int("id").StorageKey("id"),
        field.Int("link_id").StorageKey("link_id"),
        field.Int("tag_id").StorageKey("tag_id"),
    }
}

func (LinkTag) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("link", Link.Type).Ref("link_tags").Field("link_id").Unique().Required(),
        edge.From("tag", Tag.Type).Ref("link_tags").Field("tag_id").Unique().Required(),
    }
}
```

### Step 2: Ent コード生成とマイグレーション

**Docker環境で実行:**

```bash
# Dev Container内、またはDocker Compose環境で実行

# Ent コードを生成
go generate ./ent

# マイグレーションスクリプトを作成
# scripts/migrate.go を参考に実装

# マイグレーションを実行
go run scripts/migrate.go
```

**Docker Composeを使用している場合:**

```bash
# コンテナ内でコマンド実行
docker-compose exec dev go generate ./ent
docker-compose exec dev go run scripts/migrate.go
```

### Step 3: Repository 層の実装

`internal/repository/` ディレクトリに以下のファイルを実装してください：

- `user.go` - ユーザー関連のデータアクセス
- `link.go` - リンク関連のデータアクセス

### Step 4: Service 層の実装

`internal/service/` ディレクトリに以下のファイルを実装してください：

- `user.go` - ユーザー関連のビジネスロジック
- `link.go` - リンク関連のビジネスロジック

### Step 5: Handler 層の実装

`internal/handler/` ディレクトリに以下のファイルを実装してください：

- `auth.go` - 認証関連のハンドラー
- `link.go` - リンク関連のハンドラー
- `request/` - リクエスト構造体
- `response/` - レスポンス構造体

### Step 6: ルーティングの設定

`internal/router/router.go` を更新して、API エンドポイントを設定してください。

### Step 7: テストの実装

各層に対応するテストファイルを実装してください：

- `internal/service/*_test.go`
- `internal/repository/*_test.go`
- `internal/handler/*_test.go`

## 🧪 テスト実行

**Docker環境で実行:**

```bash
# Dev Container内で実行
go test ./...
go test -cover ./...

# または Docker Composeで実行
docker-compose exec dev go test ./...
docker-compose exec dev go test -cover ./...
```

## 🚀 アプリケーション起動

**Docker環境で実行:**

```bash
# 方法A: Dev Container内で実行
air                # ホットリロード
# または
go run .          # 通常実行

# 方法B: Docker Composeで実行
docker-compose up -d     # バックグラウンドで起動
docker-compose logs -f   # ログを確認
```

**アクセス確認:**
```bash
# ヘルスチェック
curl http://localhost:8080/health

# Hello World
curl http://localhost:8080
```

**API確認の方法:**
```bash
# 方法1: PostmanでのAPI確認（推奨）
# 1. api-doc/postman-collection.json をPostmanにインポート
# 2. api-doc/postman-environment.json をPostmanにインポート
# 3. 詳しくは api-doc/POSTMAN_GUIDE.md を参照

# 方法2: HTML版API仕様書の生成
./scripts/generate-docs.sh
# api-doc/api-docs.html が生成され、ブラウザで確認可能
```

## 📋 実装チェックリスト

### データベース設計
- [ ] Ent スキーマの定義完了
- [ ] マイグレーション実行完了
- [ ] データベース接続確認完了

### Repository 層
- [ ] UserRepository 実装完了
- [ ] LinkRepository 実装完了
- [ ] トランザクション処理の実装完了

### Service 層
- [ ] UserService 実装完了
- [ ] LinkService 実装完了
- [ ] パスワードハッシュ化の実装完了

### Handler 層
- [ ] AuthHandler 実装完了
- [ ] LinkHandler 実装完了
- [ ] リクエスト/レスポンス構造体の実装完了

### API エンドポイント
- [ ] POST /api/auth/register
- [ ] POST /api/auth/login
- [ ] GET /api/auth/profile
- [ ] PUT /api/auth/profile
- [ ] PUT /api/auth/password
- [ ] GET /api/links
- [ ] POST /api/links
- [ ] GET /api/links/:id
- [ ] PUT /api/links/:id
- [ ] DELETE /api/links/:id
- [ ] GET /api/links/my

### テスト
- [ ] Repository 層のテスト完了
- [ ] Service 層のテスト完了
- [ ] Handler 層のテスト完了
- [ ] 全テストのパス確認

## 🎓 学習のポイント

### 1. レイヤーアーキテクチャ

```
Handler Layer → Service Layer → Repository Layer → Database (Ent/MySQL)
```

### 2. 依存性注入（DI）

samber/do を使用した DI コンテナの活用

### 3. エラーハンドリング

Go らしいエラーハンドリングの実装

### 4. テスト駆動開発

t-wada スタイルのテスト実装

## 🔧 よくある問題と解決方法

詳細は `docs/TROUBLESHOOTING.md` を参照してください。

## 📚 参考資料

- [Go 公式ドキュメント](https://golang.org/doc/)
- [Gin フレームワーク](https://gin-gonic.com/)
- [Ent ORM](https://entgo.io/)
- [samber/do](https://github.com/samber/do)

---

## 🎉 完成目標

このプロジェクトを完了すると、以下のスキルが身につきます：

- Go での Web API 開発
- データベース設計とマイグレーション
- レイヤーアーキテクチャの理解
- 依存性注入の実装
- テスト駆動開発
- Docker を使った開発環境構築

頑張って実装を進めてください！🚀