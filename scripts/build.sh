#!/bin/bash
set -e

# ==============================================================================
# Script de Build Estático para Linux (Usado localmente e no Dockerfile)
# ==============================================================================

VERSION=$(cat VERSION 2>/dev/null || echo "0.1.0")
APP_NAME="${1:-$(basename "$PWD")}"
OUTPUT_DIR="dist"
OUTPUT_BIN="${OUTPUT_DIR}/${APP_NAME}-linux-static"

mkdir -p "$OUTPUT_DIR"

echo "🔧 Versão: $VERSION"
echo "🛠️  Nome do binário: $APP_NAME"
echo "📦 Compilando Go estático para Linux (amd64)..."

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
go build -ldflags="-s -w -X 'main.Version=$VERSION'" \
-a -installsuffix cgo \
-o "$OUTPUT_BIN" cmd/main.go

echo "✅ Binário gerado em: $OUTPUT_BIN"
