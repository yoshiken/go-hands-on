# フォルダ構成設計書

## 概要
社内リンク共有APIのフォルダ構成。Go/Gin + Ent + Atlasを使用したレイヤードアーキテクチャを採用。

## 全体構成

```
go-hands-on/
├── main.go                  # メインエントリーポイント
├── internal/                # プライベートコード（外部パッケージからアクセス不可）
│   ├── app/                 # アプリケーション初期化・管理
│   │   └── app.go           # App構造体・ライフサイクル管理
│   ├── container/           # DI設定
│   │   └── container.go     # samber/do 依存関係管理
│   ├── router/              # ルーティング設定
│   │   ├── router.go        # メインルーター設定
│   │   ├── auth.go          # 認証関連ルート
│   │   ├── link.go          # リンク関連ルート
│   │   └── middleware.go    # ミドルウェア設定
│   ├── handler/             # HTTPハンドラー（コントローラー層）
│   │   ├── health.go        # ヘルスチェックハンドラー
│   │   ├── auth.go          # 認証ハンドラー
│   │   ├── link.go          # リンクハンドラー
│   │   └── tag.go           # タグハンドラー
│   ├── service/             # ビジネスロジック層
│   │   ├── health.go        # ヘルスチェックサービス
│   │   ├── auth.go          # 認証ビジネスロジック
│   │   ├── link.go          # リンクビジネスロジック
│   │   └── tag.go           # タグビジネスロジック
│   ├── repository/          # データアクセス層（Entのラッパー）
│   │   ├── user.go          # ユーザーリポジトリ
│   │   ├── link.go          # リンクリポジトリ
│   │   └── tag.go           # タグリポジトリ
│   ├── response/            # レスポンス構造体
│   │   ├── error.go         # エラーレスポンス
│   │   ├── health.go        # ヘルスチェックレスポンス
│   │   ├── auth.go          # 認証レスポンスDTO
│   │   ├── link.go          # リンクレスポンスDTO
│   │   └── common.go        # 共通レスポンス構造体
│   ├── config/              # 設定管理
│   │   └── config.go        # アプリケーション設定・DB接続
│   └── testutil/            # テストユーティリティ
│       └── testutil.go      # テストヘルパー関数
├── ent/                     # Ent自動生成ファイル（Git管理対象）
│   ├── client.go            # 自動生成 - Entクライアント
│   ├── user.go              # 自動生成 - ユーザーエンティティ
│   ├── link.go              # 自動生成 - リンクエンティティ
│   ├── linktag.go           # 自動生成 - リンクタグ中間エンティティ
│   ├── tag.go               # 自動生成 - タグエンティティ
│   ├── migrate/             # 自動生成マイグレーション
│   ├── schema/              # スキーマ定義（手動編集）
│   │   ├── user.go          # ユーザースキーマ
│   │   ├── link.go          # リンクスキーマ
│   │   └── tag.go           # タグスキーマ
│   └── ...                  # その他自動生成ファイル
├── migrations/              # Atlas管理のマイグレーション
│   ├── 20241218000001_init.sql      # 初期マイグレーション
│   ├── 20241218000002_add_tags.sql  # タグ機能追加
│   └── atlas.sum            # Atlas チェックサム
├── api-doc/                 # API仕様書
│   └── api-spec.yml         # OpenAPI仕様書
├── docs/                    # プロジェクトドキュメント
│   ├── architecture.md      # アーキテクチャ設計書
│   ├── database-design.md   # データベース設計書
│   └── folder-structure.md  # このファイル
├── scripts/                 # ビルド・運用スクリプト
│   ├── generate.sh          # ent generate実行
│   └── migrate.sh           # atlas migrate実行
├── tests/                   # テストディレクトリ
│   └── integration/         # 統合テスト
│       └── health_test.go   # ヘルスチェック統合テスト
├── .devcontainer/           # 開発環境設定
│   └── devcontainer.json    # VS Code Dev Container設定
├── atlas.hcl                # Atlas設定ファイル
├── docker-compose.dev.yml   # 開発用Docker設定
├── Dockerfile.dev           # 開発用Dockerfile
├── .air.toml                # Air（ホットリロード）設定
├── .env.example             # 環境変数サンプル
├── .gitignore               # Git管理外ファイル設定
├── Makefile                 # ビルドタスク定義
├── README.md                # プロジェクト概要
├── requirements.md          # 開発課題仕様書
├── go.mod                   # Go modules設定
└── go.sum                   # 依存関係チェックサム
```

## 各レイヤーの責務

### 1. ルーティング層（`internal/router/`）
**責務**: HTTPリクエストのルーティングとミドルウェア設定
- `router.go`: メインルーター設定、依存注入
- `auth.go`: 認証関連エンドポイント定義
- `link.go`: リンク関連エンドポイント定義

**特徴**:
- ハンドラーの依存注入
- ルートグループによる整理
- ミドルウェアの適用範囲制御

### 2. ハンドラー層（`internal/handler/`）
**責務**: HTTPリクエスト/レスポンスの処理
- リクエストのパースとバリデーション
- サービス層の呼び出し
- レスポンス形成とHTTPステータス設定

**データフロー**:
```
HTTPリクエスト → ハンドラー → サービス → リポジトリ → データベース
```

### 3. サービス層（`internal/service/`）
**責務**: ビジネスロジック実行
- ドメインルールの実装
- 複数リポジトリの協調
- トランザクション管理

**依存関係**: リポジトリ層のみに依存

### 4. リポジトリ層（`internal/repository/`）
**責務**: データアクセス抽象化
- Entクライアントのラッパー
- クエリ実行とデータマッピング
- データベース固有処理の隠蔽

### 5. Request/Response層
**責務**: データ転送オブジェクト定義
- `internal/request/`: APIリクエスト構造体・バリデーション
- `internal/response/`: APIレスポンス構造体・フォーマット

## Ent + Atlas 統合

### Entスキーマ（`ent/schema/`）
```go
// ent/schema/user.go
package schema

import (
    "entgo.io/ent"
    "entgo.io/ent/schema/field"
)

type User struct {
    ent.Schema
}

func (User) Fields() []ent.Field {
    return []ent.Field{
        field.String("email").Unique(),
        field.String("password_hash"),
        field.String("name"),
    }
}
```

### Atlas設定（`atlas.hcl`）
```hcl
data "external_schema" "gorm" {
  program = [
    "go", "run", "-mod=mod",
    "entgo.io/ent/cmd/ent", "describe", "./ent/schema"
  ]
}

env "local" {
  src = data.external_schema.gorm.url
  dev = "docker://mysql/8/dev"
  url = "mysql://root:password@localhost:3306/go_hands_on"
  migration {
    dir = "file://migrations"
  }
}
```

## ファイル命名規則

### Go ファイル
- **パッケージ名**: 小文字、単語区切りなし（例: `handler`, `repository`）
- **ファイル名**: 小文字、アンダースコア区切り（例: `auth_handler.go`）
- **構造体名**: パスカルケース（例: `AuthHandler`）
- **メソッド名**: パスカルケース（公開）、キャメルケース（非公開）

### API エンドポイント
- **RESTful設計**: `/api/resource` パターン
- **バージョニング**: 必要に応じて `/api/v1/resource`
- **ケバブケース**: 複数単語は `-` で区切り

## 依存関係の流れ

```
cmd/server → router → handler → service → repository → ent
     ↓         ↓        ↓         ↓          ↓
   main.go → DI → HTTP処理 → ビジネス → データ → DB
```

**重要原則**:
- 上位層は下位層に依存可能
- 下位層は上位層に依存不可
- 同一層内での相互依存は最小化

## 開発ワークフロー

### 1. スキーマ変更時
```bash
# 1. Entスキーマ編集
vim ent/schema/user.go

# 2. Entコード生成
go generate ./ent

# 3. マイグレーション作成
atlas migrate diff --env local

# 4. マイグレーション実行
atlas migrate apply --env local
```

### 2. 新機能追加時
```bash
# 1. スキーマ定義
# 2. Repository実装
# 3. Service実装
# 4. Handler実装
# 5. Router登録
# 6. テスト作成
```

## テスト戦略

### 単体テスト
- **Handler**: モック化したService使用
- **Service**: モック化したRepository使用
- **Repository**: テスト用DB使用

### 統合テスト
- **API**: 実際のHTTPリクエスト
- **Database**: TestContainer使用

## セキュリティ考慮事項

### ディレクトリ構成での対策
- `internal/`: 外部パッケージからのアクセス制限
- `pkg/`: 再利用可能な公開パッケージのみ
- 設定ファイル: 環境変数とファイル分離

### 認証・認可
- JWT トークンによる認証
- ミドルウェアでの認証チェック
- リソースレベルでの認可制御

この構成により、保守性・テスタビリティ・拡張性を確保した設計となります。