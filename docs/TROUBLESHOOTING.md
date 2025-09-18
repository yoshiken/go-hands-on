# トラブルシューティングガイド

このドキュメントでは、Go Hands-on Project の実装で発生しやすい問題と解決方法をまとめています。

## 🚨 よくある問題と解決方法

### 1. Entスキーマ関連のエラー

#### エラー: "O2M edge cannot use Through"

```
Error: building ent codegen assets: load graph: Link.link_tags: O2M edge cannot use Through
```

**原因**: リレーションの定義が正しくない

**解決方法**:
```go
// ❌ 間違った書き方
edge.From("tags", LinkTag.Type).Ref("link").Through("link_tags", LinkTag.Type)

// ✅ 正しい書き方
edge.To("link_tags", LinkTag.Type)
```

#### エラー: "field not found"

```
Error: field "user_id" not found in LinkTag
```

**原因**: Edge で参照しているフィールドが Fields() に定義されていない

**解決方法**:
```go
func (LinkTag) Fields() []ent.Field {
    return []ent.Field{
        field.Int("id").StorageKey("id"),
        field.Int("link_id").StorageKey("link_id"), // ← このフィールドが必要
        field.Int("tag_id").StorageKey("tag_id"),   // ← このフィールドが必要
    }
}
```

### 2. データベース関連のエラー

#### エラー: Foreign key constraint fails

```
Error: Cannot delete or update a parent row: a foreign key constraint fails
```

**原因**: 外部キー制約により、関連レコードがある状態で親レコードを削除しようとしている

**解決方法**: トランザクションを使用して正しい順序で削除する
```go
func (r *UserRepository) Delete(ctx context.Context, id int) error {
    tx, err := r.client.Tx(ctx)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // 1. まずリンクを削除
    _, err = tx.Link.Delete().Where(link.UserID(id)).Exec(ctx)
    if err != nil {
        return err
    }

    // 2. user_infoを削除
    _, err = tx.UserInfo.Delete().Where(userinfo.UserID(id)).Exec(ctx)
    if err != nil {
        return err
    }

    // 3. 最後にusersを削除
    err = tx.User.DeleteOneID(id).Exec(ctx)
    if err != nil {
        return err
    }

    return tx.Commit()
}
```

#### エラー: "user.Edges.Info is nil"

```
panic: runtime error: invalid memory address or nil pointer dereference
```

**原因**: WithInfo() を使わずにユーザーを取得している

**解決方法**:
```go
// ❌ 間違った書き方（Edges.Info が nil になる）
user, err := client.User.Get(ctx, id)

// ✅ 正しい書き方
user, err := client.User.Query().Where(user.ID(id)).WithInfo().Only(ctx)
```

### 3. 環境変数関連のエラー

#### エラー: "JWT_SECRET environment variable is not set"

**原因**: 環境変数が設定されていない

**解決方法**:
```bash
# .env ファイルを作成
cp .env.example .env

# または環境変数を直接設定
export JWT_SECRET="your-secret-key-here-should-be-at-least-32-chars-long"
```

#### エラー: Database connection failed

**原因**: データベースの接続情報が正しくないか、MySQL が起動していない

**解決方法**:
```bash
# MySQL を Docker で起動
docker-compose up -d

# 接続確認
mysql -h localhost -P 3306 -u root -ppassword -e "SHOW DATABASES;"
```

### 4. Go モジュール関連のエラー

#### エラー: "module not found"

```
go: github.com/yoshiken/go-hands-on/ent@v0.0.0 not found
```

**解決方法**:
```bash
# モジュールを初期化（まだ実行していない場合）
go mod init github.com/yoshiken/go-hands-on

# 依存関係を更新
go mod tidy
```

#### エラー: "cannot find package"

**原因**: 必要なパッケージがインストールされていない

**解決方法**:
```bash
# 必要な依存関係を追加
go get github.com/gin-gonic/gin
go get github.com/samber/do/v2
go get golang.org/x/crypto/bcrypt
go get github.com/go-sql-driver/mysql
go get github.com/stretchr/testify
```

### 5. テスト関連のエラー

#### エラー: "enttest: database not supported"

**原因**: SQLite ドライバーが適切にインポートされていない

**解決方法**:
```go
import (
    _ "github.com/mattn/go-sqlite3" // ← この行を追加
)
```

#### エラー: Test timeout

**原因**: データベース接続でタイムアウトが発生している

**解決方法**:
```go
// テスト用のタイムアウト設定
client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
defer client.Close()
```

### 6. Gin関連のエラー

#### エラー: "404 page not found"

**原因**: ルートが正しく設定されていない

**解決方法**:
1. `router.go` でルートが正しく定義されているか確認
2. ハンドラー関数が正しく実装されているか確認

```go
// ルートの定義例
api := r.Group("/api")
{
    links := api.Group("/links")
    {
        links.GET("", linkHandler.List)      // GET /api/links
        links.GET("/:id", linkHandler.GetByID) // GET /api/links/:id
    }
}
```

#### エラー: "ShouldBindJSON failed"

**原因**: リクエストボディの JSON 形式が正しくない

**解決方法**:
1. リクエスト構造体のタグが正しいか確認
2. JSON フィールド名が一致しているか確認

```go
type CreateLinkRequest struct {
    URL         string `json:"url" binding:"required,url"`
    Title       string `json:"title" binding:"required"`
    Description string `json:"description"`
    Category    string `json:"category"`
}
```

### 7. Docker関連のエラー

#### エラー: "bind: address already in use"

**原因**: ポートが既に使用されている

**解決方法**:
```bash
# 使用されているポートを確認
lsof -i :8080

# プロセスを終了
kill -9 <PID>

# または別のポートを使用
export PORT=8081
```

#### エラー: "MySQL connection refused"

**原因**: MySQL コンテナが起動していない

**解決方法**:
```bash
# Docker Compose でサービス状態を確認
docker-compose ps

# MySQL を再起動
docker-compose restart mysql

# ログを確認
docker-compose logs mysql
```

## 🔍 デバッグのコツ

### 1. ログの活用

```go
// デバッグ用のログを追加
log.Printf("User ID: %d, Email: %s", user.ID, user.Edges.Info.Email)
```

### 2. エラーの詳細確認

```go
// エラーの詳細を出力
if err != nil {
    log.Printf("Error details: %+v", err)
    return err
}
```

### 3. データベースクエリの確認

```bash
# MySQLのクエリログを有効にする
docker-compose logs mysql | grep "Query"
```

## 📋 チェックリスト

実装に詰まった時は、以下をチェックしてください：

### 環境設定
- [ ] `.env` ファイルが正しく設定されている
- [ ] MySQL が起動している
- [ ] Go モジュールが正しく初期化されている

### Entスキーマ
- [ ] Fields() にすべての必要フィールドが定義されている
- [ ] Edges() のリレーションが正しく設定されている
- [ ] StorageKey が適切に設定されている

### データベース操作
- [ ] WithInfo(), WithLinks() などを使って関連データを取得している
- [ ] トランザクションが必要な場面で使用している
- [ ] 外部キー制約を考慮した削除順序になっている

### API実装
- [ ] ルートが正しく設定されている
- [ ] リクエスト/レスポンス構造体のJSONタグが正しい
- [ ] エラーハンドリングが適切に実装されている

## 🆘 それでも解決しない場合

1. エラーメッセージをGoogle検索
2. Go公式ドキュメント、Gin、Entの公式ドキュメントを確認
3. GitHubのIssuesを確認
4. Stack Overflow で類似の問題を検索

## 📚 参考リンク

- [Ent Documentation](https://entgo.io/docs/getting-started)
- [Gin Documentation](https://gin-gonic.com/docs/)
- [Go Error Handling](https://golang.org/doc/effective_go.html#errors)
- [MySQL 8.0 Reference Manual](https://dev.mysql.com/doc/refman/8.0/en/)

頑張ってデバッグしてください！🚀