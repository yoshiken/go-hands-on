# アーキテクチャ設計書

## 概要
このプロジェクトは、Go/Gin + MySQL を使用したRESTful APIアプリケーションです。
レイヤードアーキテクチャとDependency Injection（DI）パターンを採用し、保守性と拡張性を重視した設計になっています。

## アーキテクチャパターン

### 1. レイヤードアーキテクチャ

```
┌─────────────────────┐
│    main.go          │  ← エントリーポイント
└─────────────────────┘
           │
┌─────────────────────┐
│    App層            │  ← アプリケーション初期化・起動管理
│  (internal/app)     │
└─────────────────────┘
           │
┌─────────────────────┐
│   Container層       │  ← 依存関係管理 (samber/do)
│ (internal/container)│
└─────────────────────┘
           │
┌─────────────────────┐
│   Router層          │  ← ルーティング定義
│ (internal/router)   │
└─────────────────────┘
           │
┌─────────────────────┐
│   Handler層         │  ← HTTPリクエスト処理・レスポンス生成
│ (internal/handler)  │
└─────────────────────┘
           │
┌─────────────────────┐
│   Service層         │  ← ビジネスロジック実装
│ (internal/service)  │
└─────────────────────┘
           │
┌─────────────────────┐
│   Repository層      │  ← データアクセス抽象化
│ (internal/repository)│  (将来実装予定)
└─────────────────────┘
           │
┌─────────────────────┐
│     Ent/MySQL       │  ← データベース
└─────────────────────┘
```

### 2. Dependency Injection (samber/do)

**採用理由:**
- 型安全な依存関係管理
- 自動的な依存関係解決
- シングルトンパターンの自動管理
- テスト時のモック注入が容易

**実装例:**
```go
// プロバイダー登録
do.Provide[*service.HealthService](container, NewHealthService)

// 依存関係注入
func NewHealthHandler(i do.Injector) (*handler.HealthHandler, error) {
    healthService, err := do.Invoke[*service.HealthService](i)
    if err != nil {
        return nil, fmt.Errorf("failed to get health service: %w", err)
    }
    return handler.NewHealthHandler(healthService), nil
}
```

## ファイル構成

### main.go
- **責務**: アプリケーションのエントリーポイント
- **特徴**: 最小限のコード、app層に委譲
- **重要**: ビジネスロジックは含まない

```go
func main() {
    application := app.New()
    if err := application.Initialize(); err != nil {
        log.Fatalf("Failed to initialize application: %v", err)
    }
    if err := application.Run(); err != nil {
        log.Fatalf("Failed to run application: %v", err)
    }
}
```

### internal/app/app.go
- **責務**: アプリケーション全体のライフサイクル管理
- **機能**:
  - DIコンテナの初期化
  - HTTPサーバー設定
  - Graceful shutdown対応
  - シグナルハンドリング

### internal/container/container.go
- **責務**: 依存関係の定義と管理
- **特徴**: samber/do を使用した型安全なDI
- **拡張性**: 新しいサービス・ハンドラーの追加が容易

### internal/handler/
- **責務**: HTTPリクエスト/レスポンスの処理
- **原則**:
  - リクエストのパース・バリデーション
  - サービス層への委譲
  - HTTPステータスコードとレスポンス形成
  - ビジネスロジックは含まない

### internal/service/
- **責務**: ビジネスロジックの実装
- **原則**:
  - ドメインルールの実行
  - 複数リポジトリの協調
  - トランザクション管理（将来実装）
  - HTTPに関する知識は持たない

### internal/config/
- **責務**: 設定管理とデータベース接続
- **機能**:
  - 環境変数からの設定読み込み
  - データベース接続設定
  - アプリケーション設定の一元管理

### internal/response/
- **責務**: APIレスポンス構造体の定義
- **特徴**:
  - JSON形式での統一されたレスポンス
  - 型安全なレスポンス生成

## 設計原則

### 1. 依存関係の逆転 (Dependency Inversion)
- 上位層は下位層に依存するが、具象ではなく抽象に依存
- samber/do により型安全に実現

### 2. 単一責任原則 (Single Responsibility)
- 各層・各ファイルは単一の責務を持つ
- 変更理由は一つだけ

### 3. 開放・閉鎖原則 (Open/Closed)
- 拡張に対して開いている（新機能追加が容易）
- 修正に対して閉じている（既存コードの変更を最小化）

### 4. 関心の分離 (Separation of Concerns)
- HTTP処理、ビジネスロジック、データアクセスを分離
- 各層が独立してテスト可能

## 拡張時のガイドライン

### 新しいAPIエンドポイント追加
1. `internal/response/` にレスポンス構造体を追加
2. `internal/service/` にビジネスロジックを実装
3. `internal/handler/` にHTTPハンドラーを実装
4. `internal/container/container.go` にDI設定を追加
5. `internal/router/router.go` にルートを追加

### 新しいサービスの追加
```go
// 1. サービス実装
type AuthService struct { /* ... */ }

// 2. ファクトリー関数
func NewAuthService(i do.Injector) (*AuthService, error) {
    db, err := do.Invoke[*sql.DB](i)
    if err != nil {
        return nil, fmt.Errorf("failed to get database: %w", err)
    }
    return NewAuthService(db), nil
}

// 3. DIコンテナに登録
do.Provide[*AuthService](container, NewAuthService)
```

## セキュリティ考慮事項

### ディレクトリ構成での対策
- `internal/`: 外部パッケージからのアクセス制限
- 設定情報の環境変数化
- 機密情報のハードコード禁止

### アプリケーションレベル
- Graceful shutdown による安全な終了
- データベース接続のプール管理
- 適切なHTTPタイムアウト設定

## パフォーマンス考慮事項

### DIコンテナ
- samber/do のシングルトン機能により、無駄なインスタンス生成を防止
- 依存関係の事前解決によるランタイムパフォーマンス向上

### データベース
- 接続プールによる効率的なリソース利用
- Prepared Statementの活用（将来実装）

この設計により、保守性・テスタビリティ・拡張性を確保しつつ、企業レベルでの開発に適用可能な構造になっています。