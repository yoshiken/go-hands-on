#!/bin/bash

# API Documentation Generator
set -e

echo "🚀 Generating API documentation..."

# 現在のディレクトリをプロジェクトルートに設定
cd "$(dirname "$0")/.."

# Dockerで文書生成を実行
docker-compose -f docker-compose.docs.yml run --rm docs-generator

echo ""
echo "🎉 API documentation generation completed!"
echo ""
echo "📁 Generated file: ./api-doc/api-docs.html"
echo "📖 Open the file in your browser:"
echo "   - macOS: open ./api-doc/api-docs.html"
echo "   - Linux: xdg-open ./api-doc/api-docs.html"
echo "   - Windows: start ./api-doc/api-docs.html"
echo "   - Or manually open: $(realpath ./api-doc/api-docs.html)"