# Postman API テストガイド

このディレクトリには、Go Hands-on Project のAPIテスト用Postmanファイルが含まれています。

## 📁 ファイル構成

- **`postman-collection.json`** - APIエンドポイントのコレクション
- **`postman-environment.json`** - 環境変数設定
- **`POSTMAN_GUIDE.md`** - このガイド（使用方法説明）

## 🚀 セットアップ手順

### 1. Postman Workspace の作成（推奨）

1. Postmanを開く
2. 左側メニューの「Workspaces」をクリック
3. 「Create Workspace」をクリック
4. Workspace名を入力（例：「Go Hands-on Project」）
5. Visibility を「Personal」または「Team」に設定
6. 「Create Workspace」をクリック

> **💡 なぜWorkspaceを作るのか？**
> - プロジェクト専用の整理された環境
> - 他のプロジェクトと混在しない
> - チーム開発の場合、メンバー間でのコレクション共有が簡単

### 2. Postmanにインポート

#### コレクションのインポート
1. 作成したWorkspace内で「Import」ボタンをクリック
2. `postman-collection.json` をドラッグ&ドロップまたは選択
3. 「Import」をクリック
4. コレクション「Go Hands-on Project - Link Sharing API」が追加される

#### 環境変数のインポート
1. Workspace内で右上の歯車アイコン「Manage Environments」をクリック
2. 「Import」をクリック
3. `postman-environment.json` をドラッグ&ドロップまたは選択
4. 「Import」をクリック
5. 右上のドロップダウンで環境を「Go Hands-on Project Environment」に設定

### 3. 開発サーバーの起動

```bash
# Docker環境で開発サーバーを起動
docker-compose up -d

# または Dev Container内で
air
```

## 📋 テストシナリオ

### 🎯 基本動作確認（Demo Workflow）

推奨順序で実行：

1. **Health Check** - サーバーの動作確認
2. **Register User** - テストユーザーの作成
3. **Create First Link** - 最初のリンク作成
4. **Get All Links** - リンク一覧取得
5. **Get My Links** - 自分のリンク取得

### 🧪 機能別テスト

#### Health Check
- Basic Health Check - 基本ヘルスチェック
- Readiness Health Check - DB接続含む詳細チェック

#### Authentication
- User Registration - ユーザー登録
- User Login - ログイン
- Get User Profile - プロフィール取得
- Update User Profile - プロフィール更新
- Update Password - パスワード変更

#### Links Management
- Get All Links - 全リンク取得
- Get Links with Pagination - ページネーション付き取得
- Search Links - リンク検索
- Filter Links by Category - カテゴリ別フィルター
- Create Link (Full/Minimal) - リンク作成
- Get Link by ID - 特定リンク取得
- Get My Links - 自分のリンク取得
- Update Link - リンク更新
- Delete Link - リンク削除

#### Error Cases
- Invalid User Registration - 不正な登録データ
- Invalid Link Creation - 不正なリンクデータ
- Get Non-existent Link - 存在しないリンク取得
- Duplicate Email Registration - 重複メール登録

## 🔧 環境変数の説明

| 変数名 | デフォルト値 | 説明 |
|--------|--------------|------|
| `baseUrl` | `http://localhost:8080` | APIサーバーのベースURL |
| `userId` | `1` | 認証用ユーザーID（登録後に更新） |
| `linkId` | `1` | テスト用リンクID |
| `jwtToken` | `""` | JWT認証トークン（将来実装用） |
| `testEmail` | `test@example.com` | テスト用メールアドレス |
| `testPassword` | `password123` | テスト用パスワード |

## 📝 使用上の注意

### 認証について
- 現在は **X-User-ID** ヘッダーでの簡易認証を使用
- 将来的にJWT認証に変更予定
- `userId` 変数はユーザー登録後のレスポンスから設定

### IDの更新
1. **User Registration** 実行後、レスポンスの `id` を `userId` 変数に設定
2. **Create Link** 実行後、レスポンスの `id` を `linkId` 変数に設定

### エラーテスト
- **Error Cases** フォルダでバリデーションエラーの確認が可能
- 400, 404, 422 などのHTTPステータスコードの動作確認

## 🚀 効率的なテスト方法

### 0. Workspace セットアップ
```
新しいWorkspaceを作成 → Collection & Environment をインポート
```

### 1. 初回セットアップ
```
Health Check → Register User → Create First Link
```

### 2. 機能テスト
```
各機能フォルダーを順次実行
```

### 3. エラーハンドリングテスト
```
Error Cases フォルダーを実行
```

### 4. パフォーマンステスト
```
Pagination、Search機能で大量データのテスト
```

## 🎯 期待される結果

### 成功レスポンス例

**User Registration**
```json
{
    "id": 1,
    "name": "Demo User",
    "email": "demo@example.com",
    "created_at": "2023-12-18T10:00:00Z"
}
```

**Links List**
```json
{
    "links": [
        {
            "id": 1,
            "url": "https://golang.org",
            "title": "Go Programming Language",
            "description": "Official Go website",
            "category": "programming",
            "user": {
                "id": 1,
                "name": "Demo User"
            },
            "created_at": "2023-12-18T10:00:00Z"
        }
    ],
    "count": 1
}
```

### エラーレスポンス例

**Validation Error**
```json
{
    "error": "Invalid request format",
    "message": "Key: 'CreateLinkRequest.URL' Error:Field validation for 'URL' failed on the 'url' tag"
}
```

## 💡 トラブルシューティング

### サーバー接続エラー
1. 開発サーバーが起動しているか確認
2. `baseUrl` が正しく設定されているか確認
3. ポート8080が使用可能か確認

### 認証エラー
1. `userId` が正しく設定されているか確認
2. ユーザー登録が完了しているか確認

### データが見つからないエラー
1. `linkId`, `userId` が存在するIDか確認
2. テストデータが作成されているか確認

---

📚 詳細なAPI仕様は [api-spec.yml](./api-spec.yml) を参照してください。