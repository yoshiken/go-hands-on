#!/bin/bash
set -e

echo "Generating Ent code..."
# Entコード生成
go generate ./ent

echo "Generating Atlas migrations..."
# Atlasマイグレーション生成
atlas migrate diff --env local

echo "Code generation completed successfully!"