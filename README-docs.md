# API Documentation

## HTMLドキュメント生成方法

### Makeコマンド使用（推奨）

```bash
# HTMLファイルを生成
make docs-generate

# 生成されたファイル: docs.html
```

### Dockerを直接使用する場合

```bash
# Dockerイメージをビルド
docker build -f Dockerfile.docs -t go-hands-on-docs .

# コンテナからHTMLファイルを取り出し
docker create --name temp-docs-container go-hands-on-docs
docker cp temp-docs-container:/usr/share/nginx/html/index.html ./docs.html
docker rm temp-docs-container
```

## 生成ファイル

- **入力**: `api-doc/api-spec.yml` (OpenAPI 3.0.3仕様書)
- **出力**: `docs.html` (Redocly生成HTML)
- **内容**: 社内リンク共有APIの全エンドポイント仕様

## 仕様書の更新

OpenAPI仕様書を更新した場合：

```bash
# HTMLを再生成
make docs-generate
```

## 生成されたHTMLファイルのクリーンアップ

```bash
# HTMLファイルを削除
make docs-clean
```

## 利用可能なMakeコマンド

- `make docs-generate`: HTMLファイル生成
- `make docs-clean`: 生成されたHTMLファイル削除
- `make docs-serve`: 開発用サーバー起動（オプション）
- `make docs-stop`: 開発用サーバー停止（オプション）