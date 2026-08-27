#!/bin/bash
set -e

# ==============================================================================
# Script para Cadastrar Credenciais Docker Hub no Repositório Atual
# Uso:
#   ./scripts/set-docker-secrets.sh
#   make docker-secrets
# ==============================================================================

if ! command -v gh >/dev/null 2>&1; then
    echo "❌ Erro: GitHub CLI (gh) não está instalado. Instale via: https://cli.github.com/"
    exit 1
fi

if ! gh auth status >/dev/null 2>&1; then
    echo "❌ Erro: GitHub CLI não está autenticado. Execute 'gh auth login' primeiro."
    exit 1
fi

CURRENT_REPO=$(gh repo view --json nameWithOwner -q .nameWithOwner 2>/dev/null || true)
if [ -z "$CURRENT_REPO" ]; then
    REMOTE_URL=$(git remote get-url origin 2>/dev/null || true)
    CURRENT_REPO=$(echo "$REMOTE_URL" | sed -E 's/.*[:/]([^/]+\/[^/]+)(\.git)?$/\1/' | sed 's/\.git$//')
fi

if [ -z "$CURRENT_REPO" ]; then
    echo "❌ Erro: Não foi possível identificar o repositório remoto atual."
    exit 1
fi

echo "🔐 Configurando credenciais do Docker Hub para o repositório:"
echo "   👉 $CURRENT_REPO"
echo ""

DOCKER_USER="$1"
DOCKER_TOKEN="$2"

if [ -z "$DOCKER_USER" ]; then
    read -p "👤 Digite seu usuário do Docker Hub: " DOCKER_USER
fi

if [ -z "$DOCKER_TOKEN" ]; then
    read -s -p "🔑 Digite seu Access Token do Docker Hub: " DOCKER_TOKEN
    echo ""
fi

if [ -z "$DOCKER_USER" ] || [ -z "$DOCKER_TOKEN" ]; then
    echo "❌ Erro: Usuário e Token do Docker Hub são obrigatórios."
    exit 1
fi

echo "⏳ Criptografando e enviando DOCKER_HUB_USERNAME..."
echo "$DOCKER_USER" | gh secret set DOCKER_HUB_USERNAME --repo "$CURRENT_REPO"

echo "⏳ Criptografando e enviando DOCKER_HUB_TOKEN..."
echo "$DOCKER_TOKEN" | gh secret set DOCKER_HUB_TOKEN --repo "$CURRENT_REPO"

# Limpeza de memória da sessão
unset DOCKER_USER DOCKER_TOKEN

echo ""
echo "✅ Credenciais do Docker Hub configuradas com sucesso no repositório '$CURRENT_REPO'!"
echo "🚀 Na próxima tag/release, a imagem Docker será publicada automaticamente no Docker Hub e no GHCR."
