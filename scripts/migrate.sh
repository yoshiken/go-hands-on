#!/bin/bash
set -e

ENV=${1:-local}

echo "Running migrations on environment: $ENV"

# Atlasマイグレーション実行
atlas migrate apply --env $ENV

echo "Migrations applied successfully!"